package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"gear-checklist-api/internal/jscompat"
)

type ProjectInput struct {
	ID        string
	UserID    string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CategoryInput struct {
	ID        string
	ProjectID string
	ParentID  *string
	Name      string
	UpdatedAt time.Time
}

type EquipmentInput struct {
	ID         string
	ProjectID  string
	CategoryID *string
	Name       string
	Weight     *float64
	Price      *float64
	Notes      *string
	UpdatedAt  time.Time
}

type LibraryItemInput struct {
	ID        string
	UserID    string
	Name      string
	Weight    *float64
	Price     *float64
	Notes     *string
	UpdatedAt time.Time
}

type PushInput struct {
	Projects   []ProjectInput
	Categories []CategoryInput
	Equipment  []EquipmentInput
	Library    []LibraryItemInput
}

type DeleteInput struct {
	Projects   []string
	Categories []string
	Equipment  []string
	Library    []string
}

type InputError struct {
	Where string
	Msg   string
}

func (e *InputError) Error() string {
	if e.Where == "" {
		return e.Msg
	}
	return e.Where + " " + e.Msg
}

func badInput(where, msg string) error {
	return &InputError{Where: where, Msg: msg}
}

var ErrUnpairedSurrogate = errors.New("请求里有无法存储的字符")

func (p ProjectInput) unpairedSurrogate() bool {
	return holdsUnpairedSurrogate(p.ID, p.Name)
}

func (c CategoryInput) unpairedSurrogate() bool {
	return holdsUnpairedSurrogate(c.ID, c.ProjectID, valueOf(c.ParentID), c.Name)
}

func (e EquipmentInput) unpairedSurrogate() bool {
	return holdsUnpairedSurrogate(e.ID, e.ProjectID, valueOf(e.CategoryID), e.Name, valueOf(e.Notes))
}

func (l LibraryItemInput) unpairedSurrogate() bool {
	return holdsUnpairedSurrogate(l.ID, l.Name, valueOf(l.Notes))
}

func holdsUnpairedSurrogate(fields ...string) bool {
	for _, field := range fields {
		if jscompat.HasUnpairedSurrogate(field) {
			return true
		}
	}
	return false
}

func valueOf(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

const maxProjectsPerPush = (65535 - 8) / 7

func DecodePush(body []byte, userID string, now time.Time) (*PushInput, error) {
	root, err := decodeRoot(body)
	if err != nil {
		return nil, err
	}
	in := &PushInput{}
	if root == nil {
		return in, nil
	}

	lists, err := objectLists(root)
	if err != nil {
		return nil, err
	}
	for _, raw := range lists["projects"] {
		in.Projects = append(in.Projects, parseProject(raw, userID, now))
	}
	if len(in.Projects) > maxProjectsPerPush {
		return nil, badInput("projects", fmt.Sprintf("一次最多推送 %d 个", maxProjectsPerPush))
	}
	for _, raw := range lists["categories"] {
		in.Categories = append(in.Categories, parseCategory(raw, now))
	}
	for _, raw := range lists["equipment"] {
		in.Equipment = append(in.Equipment, parseEquipment(raw, now))
	}
	for _, raw := range lists["library"] {
		in.Library = append(in.Library, parseLibraryItem(raw, userID, now))
	}
	return in, nil
}

func DecodeDelete(body []byte) (*DeleteInput, error) {
	root, err := decodeRoot(body)
	if err != nil {
		return nil, err
	}
	in := &DeleteInput{}
	if root == nil {
		return in, nil
	}
	for _, list := range []struct {
		key    string
		target *[]string
	}{
		{"projects", &in.Projects},
		{"categories", &in.Categories},
		{"equipment", &in.Equipment},
		{"library", &in.Library},
	} {
		items, ok := root[list.key].([]any)
		if !ok {
			continue
		}
		*list.target = uniqueStrings(items)
	}
	return in, nil
}

func decodeRoot(body []byte) (map[string]any, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, nil
	}
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		return nil, badInput("", "请求体不是合法的 JSON")
	}
	switch v := value.(type) {
	case map[string]any:
		return v, nil
	case []any:
		return nil, nil
	default:
		return nil, badInput("", "请求体必须是一个 JSON 对象")
	}
}

func objectLists(root map[string]any) (map[string][]map[string]any, error) {
	lists := map[string][]map[string]any{}
	for _, key := range []string{"projects", "categories", "equipment", "library"} {
		items, ok := root[key].([]any)
		if !ok {
			continue
		}
		objects := make([]map[string]any, 0, len(items))
		for i, item := range items {
			object, ok := item.(map[string]any)
			if !ok {
				return nil, badInput(fmt.Sprintf("%s[%d]", key, i), "必须是一个对象")
			}
			objects = append(objects, object)
		}
		lists[key] = objects
	}
	return lists, nil
}

const (
	defaultProjectName  = "未命名项目"
	defaultCategoryName = "未命名分类"
	defaultItemName     = "未命名装备"
)

func parseProject(m map[string]any, userID string, now time.Time) ProjectInput {
	return ProjectInput{
		ID:        stringOf(m, "id"),
		UserID:    userID,
		Name:      text(m, "name", defaultProjectName),
		CreatedAt: jscompat.ToDate(m["createdAt"], now),
		UpdatedAt: jscompat.ToDate(m["updatedAt"], now),
	}
}

func parseCategory(m map[string]any, now time.Time) CategoryInput {
	return CategoryInput{
		ID:        stringOf(m, "id"),
		ProjectID: stringOf(m, "projectId"),
		ParentID:  optionalString(m, "parentId"),
		Name:      text(m, "name", defaultCategoryName),
		UpdatedAt: jscompat.ToDate(m["updatedAt"], now),
	}
}

func parseEquipment(m map[string]any, now time.Time) EquipmentInput {
	return EquipmentInput{
		ID:         stringOf(m, "id"),
		ProjectID:  stringOf(m, "projectId"),
		CategoryID: optionalString(m, "categoryId"),
		Name:       text(m, "name", defaultItemName),
		Weight:     number(m, "weight"),
		Price:      number(m, "price"),
		Notes:      optionalString(m, "notes"),
		UpdatedAt:  jscompat.ToDate(m["updatedAt"], now),
	}
}

func parseLibraryItem(m map[string]any, userID string, now time.Time) LibraryItemInput {
	return LibraryItemInput{
		ID:        stringOf(m, "id"),
		UserID:    userID,
		Name:      text(m, "name", defaultItemName),
		Weight:    number(m, "weight"),
		Price:     number(m, "price"),
		Notes:     optionalString(m, "notes"),
		UpdatedAt: jscompat.ToDate(m["updatedAt"], now),
	}
}

func stringOf(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok {
		return "undefined"
	}
	return jscompat.String(v)
}

func optionalString(m map[string]any, key string) *string {
	if v, ok := m[key]; ok && v != nil {
		s := jscompat.String(v)
		return &s
	}
	return nil
}

func text(m map[string]any, key, fallback string) string {
	if v, ok := m[key]; ok && v != nil {
		return jscompat.String(v)
	}
	return fallback
}

func number(m map[string]any, key string) *float64 {
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	n, valid := jscompat.Number(v)
	if !valid || math.IsInf(n, 0) {
		return nil
	}
	if n == 0 {
		n = 0
	}
	return &n
}

func uniqueStrings(items []any) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		s := jscompat.String(item)
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
