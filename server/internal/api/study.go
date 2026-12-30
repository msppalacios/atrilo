package api

// Finding what a question is about. Each book is cut into passages of a few
// paragraphs, and a small model on this computer places them by meaning, once.

import (
	"context"
	"log"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"atrilo/internal/meaning"
)

// passage is a stretch of a book, from block First through Last.
type passage struct {
	First, Last int
	Text        string
	ends        [][2]int // each block, and where it ends in Text
}

// upTo leaves out what comes after block last.
func (p passage) upTo(last int) passage {
	for i := len(p.ends) - 1; i >= 0; i-- {
		if e := p.ends[i]; e[0] <= last {
			p.Last, p.Text = e[0], p.Text[:e[1]]
			break
		}
	}
	return p
}

// passageRunes is about 150 words: enough to answer from, and few enough that
// eight of them are still a short read for a model.
const passageRunes = 900

func cutPassages(blocks []blockRow) (out []passage) {
	var p passage
	n := 0
	for _, b := range blocks {
		if b.Kind == "img" || strings.TrimSpace(b.Text) == "" {
			continue
		}
		size := utf8.RuneCountInString(b.Text)
		// A heading begins a passage, and a full one is closed.
		if n > 0 && (b.Kind == "h" || n+size > passageRunes) {
			out = append(out, p)
			n = 0
		}
		if n == 0 {
			p = passage{First: b.N}
		} else {
			p.Text += "\n"
		}
		p.Last, p.Text = b.N, p.Text+b.Text
		p.ends = append(p.ends, [2]int{b.N, len(p.Text)})
		n += size
	}
	if n > 0 {
		out = append(out, p)
	}
	return out
}

func (s *Server) allPassages(bookID int64) ([]passage, error) {
	blocks, err := s.blocksFrom(bookID, 0, 1<<30)
	if err != nil {
		return nil, err
	}
	return cutPassages(blocks), nil
}

// study places a book's passages in the background, those near the reader
// first. It is asked for when someone is about to ask, never for a book that is
// only read. The channel closes when it is done.
func (s *Server) study(b bookRow) <-chan struct{} {
	done := make(chan struct{})
	if s.Finder == nil || b.Format == "audio" {
		close(done)
		return done
	}
	if running, busy := s.studying.LoadOrStore(b.ID, done); busy {
		return running.(chan struct{})
	}
	go func() {
		defer close(done)
		defer s.studying.Delete(b.ID)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		if err := s.placeAll(ctx, b); err != nil {
			// Answers are still found by their words.
			log.Printf("finding by meaning: %v", err)
		}
	}()
	return done
}

func (s *Server) placeAll(ctx context.Context, b bookRow) error {
	all, err := s.allPassages(b.ID)
	if err != nil {
		return err
	}
	have, err := s.placed(b.ID)
	if err != nil {
		return err
	}
	all = slices.DeleteFunc(all, func(p passage) bool { return have[p.First] != nil })
	if len(all) == 0 {
		return nil
	}
	if err := s.Finder.Ready(ctx); err != nil {
		return err
	}
	away := func(p passage) int { return max(p.First-b.Position, b.Position-p.First) }
	slices.SortFunc(all, func(x, y passage) int { return away(x) - away(y) })
	for part := range slices.Chunk(all, 8) {
		texts := make([]string, len(part))
		for i, p := range part {
			texts[i] = p.Text
		}
		vectors, err := s.Finder.Passages(ctx, texts)
		if err != nil {
			return err
		}
		tx, err := s.Store.DB.Begin()
		if err != nil {
			return err
		}
		for i, p := range part {
			if _, err := tx.Exec("INSERT OR REPLACE INTO passages(book_id, first, vector) VALUES (?,?,?)", b.ID, p.First, vectors[i].Pack()); err != nil {
				tx.Rollback()
				return err
			}
		}
		if err := tx.Commit(); err != nil {
			return err // the book may have been removed
		}
	}
	return nil
}

func (s *Server) placed(bookID int64) (map[int]meaning.Vector, error) {
	rows, err := s.Store.DB.Query("SELECT first, vector FROM passages WHERE book_id = ?", bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]meaning.Vector{}
	for rows.Next() {
		var first int
		var v []byte
		if err := rows.Scan(&first, &v); err != nil {
			return nil, err
		}
		out[first] = meaning.Unpack(v)
	}
	return out, rows.Err()
}

// about finds the passages up to block last that a question is about, best
// first: those close in meaning and those sharing its words, ranked together.
func (s *Server) about(ctx context.Context, b bookRow, question string, last int) ([]passage, error) {
	all, err := s.allPassages(b.ID)
	if err != nil {
		return nil, err
	}
	// Each list gives a passage 1/(60+rank); being high in both counts most.
	score := map[int]float64{}
	const flat = 60
	hits, err := s.find(b.ID, ftsQuery(question, " OR "), last, 30)
	if err != nil {
		return nil, err
	}
	rank := 0
	for _, h := range hits {
		i, _ := slices.BinarySearchFunc(all, h.N, func(p passage, n int) int { return p.Last - n })
		if i < len(all) && all[i].First <= h.N && score[i] == 0 {
			rank++
			score[i] = 1 / float64(flat+rank)
		}
	}
	if near := s.byMeaning(ctx, b.ID, question, all); near != nil {
		order := make([]int, 0, len(near))
		for i := range near {
			order = append(order, i)
		}
		slices.SortFunc(order, func(x, y int) int {
			if near[x] > near[y] {
				return -1
			}
			return 1
		})
		rank = 0
		for _, i := range order {
			if all[i].First > last {
				continue
			}
			if rank++; rank > 30 {
				break
			}
			score[i] += 1 / float64(flat+rank)
		}
	}
	best := make([]int, 0, len(score))
	for i := range score {
		best = append(best, i)
	}
	slices.SortFunc(best, func(x, y int) int {
		switch {
		case score[x] > score[y]:
			return -1
		case score[x] < score[y]:
			return 1
		}
		return x - y
	})
	out := make([]passage, len(best))
	for k, i := range best {
		out[k] = all[i]
	}
	return out, nil
}

// byMeaning is how close each placed passage is to the question, or nil while
// that cannot be said.
func (s *Server) byMeaning(ctx context.Context, bookID int64, question string, all []passage) map[int]float32 {
	if s.Finder == nil {
		return nil
	}
	placed, err := s.placed(bookID)
	if err != nil || len(placed) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	q, err := s.Finder.Question(ctx, question)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("finding by meaning: %v", err)
		}
		return nil
	}
	out := map[int]float32{}
	for i, p := range all {
		if v := placed[p.First]; v != nil {
			out[i] = q.Near(v)
		}
	}
	return out
}
