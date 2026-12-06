package control

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

func TestRuleEntryTemplatesCRUDAndIsolation(t *testing.T) {
	f := newSecurityFixture(t)
	ctx := context.Background()
	var ingress, egress int64
	if err := f.p.QueryRow(ctx, `INSERT INTO nodes(name,token_hash,ingress_enabled,protocol_version) VALUES($1,$2,true,24) RETURNING id`, Secret(), Secret()).Scan(&ingress); err != nil {
		t.Fatal(err)
	}
	if err := f.p.QueryRow(ctx, `INSERT INTO nodes(name,token_hash,tunnel_exit_enabled,protocol_version) VALUES($1,$2,true,24) RETURNING id`, Secret(), Secret()).Scan(&egress); err != nil {
		t.Fatal(err)
	}
	testAuthorize(t, f.p, f.user, ingress)
	testAuthorize(t, f.p, f.user, egress)
	t.Cleanup(func() {
		f.p.Exec(ctx, "DELETE FROM grants WHERE node_id=ANY($1)", []int64{ingress, egress})
		f.p.Exec(ctx, "DELETE FROM nodes WHERE id=ANY($1)", []int64{ingress, egress})
	})

	body := map[string]any{"name": " 双线模板 ", "entries": []map[string]any{
		{"node_id": ingress, "egress_node_id": egress, "egress_group_id": 0},
		{"node_id": egress, "egress_node_id": 0, "egress_group_id": 0},
	}}
	w := f.request(f.user, "rule-entry-templates", "POST", body)
	securityStatus(t, w, 200)
	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.ID == 0 {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	securityStatus(t, f.request(f.user, "rule-entry-templates", "POST", body), 409)

	w = f.request(f.user, "rule-entry-templates", "GET", nil)
	securityStatus(t, w, 200)
	var list []ruleEntryTemplate
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Name != "双线模板" || len(list[0].Entries) != 2 || list[0].Entries[0].EgressNodeID != egress {
		t.Fatalf("unexpected template list: %s", w.Body.String())
	}

	w = f.request(f.other, "rule-entry-templates", "GET", nil)
	securityStatus(t, w, 200)
	if !strings.Contains(w.Body.String(), "[]") {
		t.Fatalf("foreign template exposed: %s", w.Body.String())
	}
	securityStatus(t, f.request(f.other, "rule-entry-templates/"+strconv.FormatInt(created.ID, 10), "DELETE", nil), 404)

	// Administrators manage another account's templates through the scoped API.
	managed := "admin/users/" + strconv.FormatInt(f.user, 10) + "/rule-entry-templates"
	w = f.request(f.admin, managed, "GET", nil)
	securityStatus(t, w, 200)
	if !strings.Contains(w.Body.String(), "双线模板") {
		t.Fatalf("managed template list missing template: %s", w.Body.String())
	}
	w = f.request(f.admin, managed+"/"+strconv.FormatInt(created.ID, 10), "PUT", map[string]any{"name": "改名模板", "entries": body["entries"]})
	securityStatus(t, w, 200)
	w = f.request(f.user, "rule-entry-templates", "GET", nil)
	if !strings.Contains(w.Body.String(), "改名模板") {
		t.Fatalf("template rename not persisted: %s", w.Body.String())
	}

	// The same egress may be reused by several entries.
	w = f.request(f.user, "rule-entry-templates", "POST", map[string]any{"name": "共用出口", "entries": []map[string]any{
		{"node_id": ingress, "egress_node_id": egress, "egress_group_id": 0},
		{"node_id": egress, "egress_node_id": egress, "egress_group_id": 0},
	}})
	securityStatus(t, w, 200)
	var second struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &second); err != nil || second.ID == 0 {
		t.Fatalf("create second template: %d %s", w.Code, w.Body.String())
	}

	// Invalid references and shapes are rejected.
	securityStatus(t, f.request(f.user, "rule-entry-templates", "POST", map[string]any{"name": "重复入口", "entries": []map[string]any{
		{"node_id": ingress, "egress_node_id": 0, "egress_group_id": 0},
		{"node_id": ingress, "egress_node_id": 0, "egress_group_id": 0},
	}}), 400)
	securityStatus(t, f.request(f.other, "rule-entry-templates", "POST", map[string]any{"name": "越权节点", "entries": []map[string]any{
		{"node_id": ingress, "egress_node_id": 0, "egress_group_id": 0},
	}}), 400)
	securityStatus(t, f.request(f.user, "rule-entry-templates", "POST", map[string]any{"name": strings.Repeat("长", 65), "entries": []map[string]any{
		{"node_id": ingress, "egress_node_id": 0, "egress_group_id": 0},
	}}), 400)

	securityStatus(t, f.request(f.user, "rule-entry-templates/"+strconv.FormatInt(created.ID, 10), "DELETE", nil), 200)
	w = f.request(f.user, "rule-entry-templates", "GET", nil)
	if body := w.Body.String(); strings.Contains(body, "改名模板") || !strings.Contains(body, "共用出口") {
		t.Fatalf("deleting one template affected the wrong rows: %s", body)
	}
	securityStatus(t, f.request(f.user, "rule-entry-templates/"+strconv.FormatInt(second.ID, 10), "DELETE", nil), 200)
	w = f.request(f.user, "rule-entry-templates", "GET", nil)
	if !strings.Contains(w.Body.String(), "[]") {
		t.Fatalf("template not deleted: %s", w.Body.String())
	}
}
