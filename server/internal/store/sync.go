package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
)

type SyncData struct {
	Projects   []Project     `json:"projects"`
	Categories []Category    `json:"categories"`
	Equipment  []Equipment   `json:"equipment"`
	Library    []LibraryItem `json:"library"`
}

type Project struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Name      string    `json:"name"`
	CreatedAt DateTime  `json:"createdAt"`
	UpdatedAt DateTime  `json:"updatedAt"`
	DeletedAt *DateTime `json:"deletedAt"`
}

type Category struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"projectId"`
	ParentID  *string   `json:"parentId"`
	Name      string    `json:"name"`
	UpdatedAt DateTime  `json:"updatedAt"`
	DeletedAt *DateTime `json:"deletedAt"`
}

type Equipment struct {
	ID         string    `json:"id"`
	ProjectID  string    `json:"projectId"`
	CategoryID *string   `json:"categoryId"`
	Name       string    `json:"name"`
	Weight     *Float    `json:"weight"`
	Price      *Float    `json:"price"`
	Notes      *string   `json:"notes"`
	UpdatedAt  DateTime  `json:"updatedAt"`
	DeletedAt  *DateTime `json:"deletedAt"`
}

type LibraryItem struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Name      string    `json:"name"`
	Weight    *Float    `json:"weight"`
	Price     *Float    `json:"price"`
	Notes     *string   `json:"notes"`
	UpdatedAt DateTime  `json:"updatedAt"`
	DeletedAt *DateTime `json:"deletedAt"`
}

const liveProjectsOf = "(SELECT id FROM Project WHERE userId = ? AND deletedAt IS NULL)"

const (
	selectProjects = `SELECT id, userId, name, createdAt, updatedAt, deletedAt
FROM Project WHERE userId = ? AND deletedAt IS NULL ORDER BY id`

	selectCategories = `SELECT id, projectId, parentId, name, updatedAt, deletedAt
FROM Category WHERE projectId IN ` + liveProjectsOf + ` AND deletedAt IS NULL ORDER BY id`

	selectEquipment = `SELECT id, projectId, categoryId, name, weight, price, notes, updatedAt, deletedAt
FROM Equipment WHERE projectId IN ` + liveProjectsOf + ` AND deletedAt IS NULL ORDER BY id`

	selectLibrary = `SELECT id, userId, name, weight, price, notes, updatedAt, deletedAt
FROM LibraryItem WHERE userId = ? AND deletedAt IS NULL ORDER BY id`
)

func (s *Store) Pull(ctx context.Context, userID string) (SyncData, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return SyncData{}, fmt.Errorf("开始读取失败: %w", err)
	}
	defer tx.Rollback()

	data := SyncData{}
	if data.Projects, err = collect(ctx, tx, selectProjects, []any{userID}, scanProject); err != nil {
		return SyncData{}, fmt.Errorf("读取项目失败: %w", err)
	}
	if data.Categories, err = collect(ctx, tx, selectCategories, []any{userID}, scanCategory); err != nil {
		return SyncData{}, fmt.Errorf("读取分类失败: %w", err)
	}
	if data.Equipment, err = collect(ctx, tx, selectEquipment, []any{userID}, scanEquipment); err != nil {
		return SyncData{}, fmt.Errorf("读取装备失败: %w", err)
	}
	if data.Library, err = collect(ctx, tx, selectLibrary, []any{userID}, scanLibraryItem); err != nil {
		return SyncData{}, fmt.Errorf("读取收藏库失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return SyncData{}, fmt.Errorf("结束读取失败: %w", err)
	}
	return data, nil
}

const keepOwnProject = "incoming.userId = Project.userId AND incoming.updatedAt >= Project.updatedAt"

const upsertProject = `
INSERT INTO Project (id, userId, name, createdAt, updatedAt, deletedAt)
VALUES (?, ?, ?, ?, ?, NULL) AS incoming
ON DUPLICATE KEY UPDATE
  name = IF(` + keepOwnProject + `, incoming.name, Project.name),
  updatedAt = IF(` + keepOwnProject + `, incoming.updatedAt, Project.updatedAt)`

const keepOwnLibraryItem = "incoming.userId = LibraryItem.userId AND incoming.updatedAt >= LibraryItem.updatedAt"

const upsertLibraryItem = `
INSERT INTO LibraryItem (id, userId, name, weight, price, notes, updatedAt, deletedAt)
VALUES (?, ?, ?, ?, ?, ?, ?, NULL) AS incoming
ON DUPLICATE KEY UPDATE
  name = IF(` + keepOwnLibraryItem + `, incoming.name, LibraryItem.name),
  weight = IF(` + keepOwnLibraryItem + `, incoming.weight, LibraryItem.weight),
  price = IF(` + keepOwnLibraryItem + `, incoming.price, LibraryItem.price),
  notes = IF(` + keepOwnLibraryItem + `, incoming.notes, LibraryItem.notes),
  updatedAt = IF(` + keepOwnLibraryItem + `, incoming.updatedAt, LibraryItem.updatedAt)`

const inListLimit = 500

func (s *Store) Push(ctx context.Context, userID string, in *PushInput) error {

	for _, p := range in.Projects {
		if p.unpairedSurrogate() {
			return ErrUnpairedSurrogate
		}
	}
	for _, l := range in.Library {
		if l.unpairedSurrogate() {
			return ErrUnpairedSurrogate
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始写入失败: %w", err)
	}
	defer tx.Rollback()

	byID(in.Projects, func(p ProjectInput) string { return p.ID })
	err = runEach(ctx, tx, upsertProject, in.Projects, func(p ProjectInput) []any {
		return []any{p.ID, userID, p.Name, p.CreatedAt, p.UpdatedAt}
	})
	if err != nil {
		return fmt.Errorf("写入项目失败: %w", err)
	}

	owned, err := ownedProjectIDs(ctx, tx, userID, in.Projects)
	if err != nil {
		return err
	}

	err = pushChildren(ctx, tx, "Category",
		[]string{"id", "projectId", "parentId", "name", "updatedAt"},
		[]string{"projectId", "parentId", "name", "updatedAt"},
		owned, in.Categories,
		func(c CategoryInput) string { return c.ID },
		func(c CategoryInput) string { return c.ProjectID },
		func(c CategoryInput) bool { return !c.unpairedSurrogate() },
		func(c CategoryInput) []any {
			return []any{c.ID, c.ProjectID, stringArg(c.ParentID), c.Name, c.UpdatedAt}
		})
	if err != nil {
		if errors.Is(err, ErrUnpairedSurrogate) {
			return err
		}
		return fmt.Errorf("写入分类失败: %w", err)
	}

	err = pushChildren(ctx, tx, "Equipment",
		[]string{"id", "projectId", "categoryId", "name", "weight", "price", "notes", "updatedAt"},
		[]string{"projectId", "categoryId", "name", "weight", "price", "notes", "updatedAt"},
		owned, in.Equipment,
		func(e EquipmentInput) string { return e.ID },
		func(e EquipmentInput) string { return e.ProjectID },
		func(e EquipmentInput) bool { return !e.unpairedSurrogate() },
		func(e EquipmentInput) []any {
			return []any{e.ID, e.ProjectID, stringArg(e.CategoryID), e.Name, e.Weight, e.Price, e.Notes, e.UpdatedAt}
		})
	if err != nil {
		if errors.Is(err, ErrUnpairedSurrogate) {
			return err
		}
		return fmt.Errorf("写入装备失败: %w", err)
	}

	byID(in.Library, func(l LibraryItemInput) string { return l.ID })
	err = runEach(ctx, tx, upsertLibraryItem, in.Library, func(l LibraryItemInput) []any {
		return []any{l.ID, userID, l.Name, l.Weight, l.Price, l.Notes, l.UpdatedAt}
	})
	if err != nil {
		return fmt.Errorf("写入收藏库失败: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交写入失败: %w", err)
	}
	return nil
}

func pushChildren[T any](ctx context.Context, tx *sql.Tx, table string, inserts, updates []string,
	owned []string, rows []T, idOf, projectOf func(T) string, storable func(T) bool, argsOf func(T) []any) error {
	isOwned := make(map[string]bool, len(owned))
	ownedArgs := make([]any, len(owned))
	for i, id := range owned {
		isOwned[id] = true
		ownedArgs[i] = id
	}

	kept := make([]T, 0, len(rows))
	for _, row := range rows {
		if isOwned[projectOf(row)] {
			kept = append(kept, row)
		}
	}
	byID(kept, idOf)
	for _, row := range kept {
		if !storable(row) {
			return ErrUnpairedSurrogate
		}
	}

	return runEach(ctx, tx, childUpsert(table, inserts, updates, len(owned)), kept, func(row T) []any {
		args := argsOf(row)

		for range len(updates) {
			args = append(args, ownedArgs...)
		}
		return args
	})
}

func childUpsert(table string, inserts, updates []string, ownedCount int) string {
	condition := fmt.Sprintf("%[1]s.projectId IN (%s) AND incoming.updatedAt >= %[1]s.updatedAt",
		table, placeholders(ownedCount))
	assignments := make([]string, len(updates))
	for i, column := range updates {
		assignments[i] = fmt.Sprintf("%s = IF(%s, incoming.%s, %s.%s)", column, condition, column, table, column)
	}
	return fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) AS incoming ON DUPLICATE KEY UPDATE %s",
		table, strings.Join(inserts, ", "), placeholders(len(inserts)), strings.Join(assignments, ", "))
}

func ownedProjectIDs(ctx context.Context, tx *sql.Tx, userID string, pushed []ProjectInput) ([]string, error) {
	seen := make(map[string]bool, len(pushed))
	ids := make([]string, 0, len(pushed))
	for _, p := range pushed {
		if !seen[p.ID] {
			seen[p.ID] = true
			ids = append(ids, p.ID)
		}
	}

	var owned []string
	for chunk := range slices.Chunk(ids, inListLimit) {
		args := make([]any, 0, len(chunk)+1)
		args = append(args, userID)
		for _, id := range chunk {
			args = append(args, id)
		}
		found, err := collect(ctx, tx,
			"SELECT id FROM Project WHERE userId = ? AND id IN ("+placeholders(len(chunk))+") ORDER BY id",
			args, scanString)
		if err != nil {
			return nil, fmt.Errorf("查询项目归属失败: %w", err)
		}
		owned = append(owned, found...)
	}
	return owned, nil
}

func (s *Store) SoftDelete(ctx context.Context, userID string, in *DeleteInput) error {

	if holdsUnpairedSurrogate(in.Projects...) || holdsUnpairedSurrogate(in.Library...) {
		return ErrUnpairedSurrogate
	}
	if holdsUnpairedSurrogate(in.Categories...) || holdsUnpairedSurrogate(in.Equipment...) {
		var hasProject bool
		err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM Project WHERE userId = ?)", userID).Scan(&hasProject)
		if err != nil {
			return fmt.Errorf("查询项目归属失败: %w", err)
		}
		if hasProject {
			return ErrUnpairedSurrogate
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始删除失败: %w", err)
	}
	defer tx.Rollback()
	deletedAt := now()

	const ownProjects = "(SELECT id FROM Project WHERE userId = ?)"

	steps := []struct {
		what  string
		table string
		scope string
		ids   []string
	}{
		{"项目", "Project", "userId = ?", in.Projects},
		{"分类", "Category", "projectId IN " + ownProjects, in.Categories},
		{"装备", "Equipment", "projectId IN " + ownProjects, in.Equipment},
		{"收藏库", "LibraryItem", "userId = ?", in.Library},
	}
	for _, step := range steps {
		for chunk := range slices.Chunk(step.ids, inListLimit) {
			args := make([]any, 0, len(chunk)+2)
			args = append(args, deletedAt, userID)
			for _, id := range chunk {
				args = append(args, id)
			}
			query := fmt.Sprintf("UPDATE %s SET deletedAt = ? WHERE %s AND id IN (%s)",
				step.table, step.scope, placeholders(len(chunk)))
			if _, err := tx.ExecContext(ctx, query, args...); err != nil {
				return fmt.Errorf("删除%s失败: %w", step.what, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交删除失败: %w", err)
	}
	return nil
}

func runEach[T any](ctx context.Context, tx *sql.Tx, query string, items []T, argsOf func(T) []any) error {
	if len(items) == 0 {
		return nil
	}
	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, item := range items {
		if _, err := stmt.ExecContext(ctx, argsOf(item)...); err != nil {
			return fmt.Errorf("%+v: %w", item, err)
		}
	}
	return nil
}

type rowsQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func collect[T any](ctx context.Context, q rowsQuerier, query string, args []any, scan func(*sql.Rows) (T, error)) ([]T, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []T{}
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanString(rows *sql.Rows) (string, error) {
	var s string
	return s, rows.Scan(&s)
}

func scanProject(rows *sql.Rows) (Project, error) {
	var p Project
	var createdAt, updatedAt, deletedAt sql.NullTime
	err := rows.Scan(&p.ID, &p.UserID, &p.Name, &createdAt, &updatedAt, &deletedAt)
	p.CreatedAt = DateTime{Time: timeOf(createdAt)}
	p.UpdatedAt = DateTime{Time: timeOf(updatedAt)}
	p.DeletedAt = nullableTime(deletedAt)
	return p, err
}

func scanCategory(rows *sql.Rows) (Category, error) {
	var c Category
	var updatedAt, deletedAt sql.NullTime
	err := rows.Scan(&c.ID, &c.ProjectID, &c.ParentID, &c.Name, &updatedAt, &deletedAt)
	c.UpdatedAt = DateTime{Time: timeOf(updatedAt)}
	c.DeletedAt = nullableTime(deletedAt)
	return c, err
}

func scanEquipment(rows *sql.Rows) (Equipment, error) {
	var e Equipment
	var weight, price sql.NullFloat64
	var updatedAt, deletedAt sql.NullTime
	err := rows.Scan(&e.ID, &e.ProjectID, &e.CategoryID, &e.Name, &weight, &price, &e.Notes, &updatedAt, &deletedAt)
	e.Weight, e.Price = nullableFloat(weight), nullableFloat(price)
	e.UpdatedAt = DateTime{Time: timeOf(updatedAt)}
	e.DeletedAt = nullableTime(deletedAt)
	return e, err
}

func scanLibraryItem(rows *sql.Rows) (LibraryItem, error) {
	var l LibraryItem
	var weight, price sql.NullFloat64
	var updatedAt, deletedAt sql.NullTime
	err := rows.Scan(&l.ID, &l.UserID, &l.Name, &weight, &price, &l.Notes, &updatedAt, &deletedAt)
	l.Weight, l.Price = nullableFloat(weight), nullableFloat(price)
	l.UpdatedAt = DateTime{Time: timeOf(updatedAt)}
	l.DeletedAt = nullableTime(deletedAt)
	return l, err
}

func byID[T any](items []T, idOf func(T) string) {
	sort.SliceStable(items, func(i, j int) bool { return idOf(items[i]) < idOf(items[j]) })
}

func stringArg(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?, ", n), ", ")
}
