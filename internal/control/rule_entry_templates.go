package control

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// A template stores only the multi ingress/egress combination of a rule. Each
// entry is (ingress node, single egress node or egress group, or direct when
// both egress fields are zero). Other rule fields are deliberately excluded so
// a template can be applied without overwriting unrelated settings.
type ruleEntryTemplateEntry struct {
	NodeID        int64 `json:"node_id"`
	EgressNodeID  int64 `json:"egress_node_id"`
	EgressGroupID int64 `json:"egress_group_id"`
}

type ruleEntryTemplate struct {
	ID      int64                    `json:"id"`
	UserID  int64                    `json:"user_id"`
	Name    string                   `json:"name"`
	Entries []ruleEntryTemplateEntry `json:"entries"`
}

type ruleEntryTemplateInput struct {
	Name       string                   `json:"name"`
	Entries    []ruleEntryTemplateEntry `json:"entries"`
	ingressIDs []int64
	egressIDs  []int64
	groupIDs   []int64
}

func validateRuleEntryTemplate(in *ruleEntryTemplateInput) error {
	in.Name = strings.TrimSpace(in.Name)
	if n := len([]rune(in.Name)); n < 1 || n > 64 {
		return errors.New("模板名称长度为 1–64 字")
	}
	if len(in.Entries) < 1 || len(in.Entries) > 16 {
		return errors.New("模板需要 1–16 个入口")
	}
	seen := map[int64]bool{}
	seenEgress, seenGroup := map[int64]bool{}, map[int64]bool{}
	for i := range in.Entries {
		e := &in.Entries[i]
		if e.NodeID <= 0 || seen[e.NodeID] {
			return errors.New("入口节点无效或重复")
		}
		seen[e.NodeID] = true
		if e.EgressNodeID < 0 || e.EgressGroupID < 0 || e.EgressNodeID > 0 && e.EgressGroupID > 0 {
			return errors.New("出口设置无效")
		}
		in.ingressIDs = append(in.ingressIDs, e.NodeID)
		if e.EgressNodeID > 0 && !seenEgress[e.EgressNodeID] {
			seenEgress[e.EgressNodeID] = true
			in.egressIDs = append(in.egressIDs, e.EgressNodeID)
		}
		if e.EgressGroupID > 0 && !seenGroup[e.EgressGroupID] {
			seenGroup[e.EgressGroupID] = true
			in.groupIDs = append(in.groupIDs, e.EgressGroupID)
		}
	}
	return nil
}

// Referenced nodes and groups must belong to the account, otherwise a saved
// template could later apply choices the user no longer (or never) had.
func (s *Server) templateRefsAuthorized(w http.ResponseWriter, r *http.Request, userID int64, ingressIDs, egressIDs, groupIDs []int64) bool {
	ctx := r.Context()
	countEqual := func(query string, ids []int64) bool {
		var ok bool
		if e := s.Pool.QueryRow(ctx, query, userID, len(ids), ids).Scan(&ok); e != nil {
			s.dbError(w, e)
			return false
		}
		return ok
	}
	if len(ingressIDs) > 0 && !countEqual("SELECT count(*)=$2 FROM user_nodes un JOIN nodes n ON n.id=un.node_id WHERE un.user_id=$1 AND un.node_id=ANY($3::bigint[]) AND n.ingress_enabled", ingressIDs) {
		fail(w, 400, "模板包含无权使用的入口节点")
		return false
	}
	if len(egressIDs) > 0 && !countEqual("SELECT count(*)=$2 FROM user_nodes un JOIN nodes n ON n.id=un.node_id WHERE un.user_id=$1 AND un.node_id=ANY($3::bigint[]) AND n.tunnel_exit_enabled", egressIDs) {
		fail(w, 400, "模板包含无权使用的出口节点")
		return false
	}
	if len(groupIDs) > 0 && !countEqual("SELECT count(*)=$2 FROM user_node_groups WHERE user_id=$1 AND group_id=ANY($3::bigint[])", groupIDs) {
		fail(w, 400, "模板包含无权使用的出口节点组")
		return false
	}
	return true
}

func (s *Server) ruleEntryTemplates(w http.ResponseWriter, r *http.Request) {
	u := ruleActor(r)
	rows, e := s.Pool.Query(r.Context(), "SELECT id,user_id,name,entries FROM rule_entry_templates WHERE user_id=$1 ORDER BY id", u.ID)
	if e != nil {
		s.dbError(w, e)
		return
	}
	defer rows.Close()
	out := []ruleEntryTemplate{}
	for rows.Next() {
		var t ruleEntryTemplate
		var raw []byte
		if e = rows.Scan(&t.ID, &t.UserID, &t.Name, &raw); e != nil {
			s.dbError(w, e)
			return
		}
		if e = json.Unmarshal(raw, &t.Entries); e != nil {
			s.dbError(w, e)
			return
		}
		if t.Entries == nil {
			t.Entries = []ruleEntryTemplateEntry{}
		}
		out = append(out, t)
	}
	if e = rows.Err(); e != nil {
		s.dbError(w, e)
		return
	}
	writeJSON(w, 200, out)
}

func (s *Server) saveRuleEntryTemplate(w http.ResponseWriter, r *http.Request) {
	var in ruleEntryTemplateInput
	if !decode(w, r, &in) {
		return
	}
	if e := validateRuleEntryTemplate(&in); e != nil {
		fail(w, 400, e.Error())
		return
	}
	u := ruleActor(r)
	if !s.templateRefsAuthorized(w, r, u.ID, in.ingressIDs, in.egressIDs, in.groupIDs) {
		return
	}
	raw, e := json.Marshal(in.Entries)
	if e != nil {
		s.dbError(w, e)
		return
	}
	id, validID := resourceID(w, r)
	if !validID {
		return
	}
	var duplicate bool
	if e = s.Pool.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM rule_entry_templates WHERE user_id=$1 AND name=$2 AND id<>$3)", u.ID, in.Name, id).Scan(&duplicate); e != nil {
		s.dbError(w, e)
		return
	}
	if duplicate {
		fail(w, 409, "模板名称已存在")
		return
	}
	if id == 0 {
		e = s.Pool.QueryRow(r.Context(), "INSERT INTO rule_entry_templates(user_id,name,entries) VALUES($1,$2,$3) RETURNING id", u.ID, in.Name, raw).Scan(&id)
	} else {
		var owner int64
		e = s.Pool.QueryRow(r.Context(), "UPDATE rule_entry_templates SET name=$2,entries=$3 WHERE id=$1 AND user_id=$4 RETURNING user_id", id, in.Name, raw, u.ID).Scan(&owner)
	}
	if e != nil {
		s.dbError(w, e)
		return
	}
	writeJSON(w, 200, map[string]int64{"id": id})
}

func (s *Server) deleteRuleEntryTemplate(w http.ResponseWriter, r *http.Request) {
	u := ruleActor(r)
	id, validID := resourceID(w, r)
	if !validID {
		return
	}
	tag, e := s.Pool.Exec(r.Context(), "DELETE FROM rule_entry_templates WHERE id=$1 AND user_id=$2", id, u.ID)
	if e != nil {
		s.dbError(w, e)
		return
	}
	if tag.RowsAffected() == 0 {
		fail(w, 404, "模板不存在")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
