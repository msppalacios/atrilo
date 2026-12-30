package api

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"atrilo/internal/book"
)

// CheckFiction looks once at each book added before Atrilo told stories from
// other books. A reader's own choice of non-fiction is never undone.
func (s *Server) CheckFiction(ctx context.Context) {
	rows, err := s.Store.DB.Query("SELECT id, format FROM books WHERE checked = 0 AND fiction = 1 AND format IN ('epub','pdf')")
	if err != nil {
		log.Printf("checking books: %v", err)
		return
	}
	found := map[int64]string{}
	for rows.Next() {
		var id int64
		var format string
		if rows.Scan(&id, &format) == nil {
			found[id] = format
		}
	}
	rows.Close()
	for id, format := range found {
		if ctx.Err() != nil {
			return
		}
		fiction := true
		if data, err := os.ReadFile(filepath.Join(s.Store.BookDir(id), "original."+format)); err == nil {
			if b, err := book.Parse(ctx, data, ""); err == nil {
				fiction = b.Fiction()
			}
		}
		if ctx.Err() != nil {
			return
		}
		if _, err := s.Store.DB.Exec("UPDATE books SET fiction = ?, checked = 1 WHERE id = ? AND checked = 0", fiction, id); err != nil {
			log.Printf("checking books: %v", err)
			return
		}
	}
}

// colors is the version of the way a cover's colors are read.
const colors = 2

// CheckColors reads each cover's colors again when the way of reading them has
// changed.
func (s *Server) CheckColors(ctx context.Context) {
	rows, err := s.Store.DB.Query("SELECT id FROM books WHERE colors < ?", colors)
	if err != nil {
		log.Printf("reading covers: %v", err)
		return
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		if ctx.Err() != nil {
			return
		}
		var palette string
		if data, err := os.ReadFile(filepath.Join(s.Store.BookDir(id), "cover.jpg")); err == nil {
			_, palette = book.Cover(data)
		}
		set := "UPDATE books SET colors = ? WHERE id = ?"
		args := []any{colors, id}
		if palette != "" {
			set, args = "UPDATE books SET colors = ?, palette = ? WHERE id = ?", []any{colors, palette, id}
		}
		if _, err := s.Store.DB.Exec(set, args...); err != nil {
			log.Printf("reading covers: %v", err)
			return
		}
	}
}
