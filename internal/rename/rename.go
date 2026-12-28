package rename

import (
	"fmt"
	"os"
	"path/filepath"
)

type Move struct{ From, To string }

func inside(parent, path string) bool {
	rel, err := filepath.Rel(parent, path)
	return err == nil && filepath.IsLocal(rel)
}

// Check the entire batch before creating directories or moving anything.
func Check(moves []Move) error {
	for i, m := range moves {
		base := filepath.Dir(m.From)
		if !inside(base, m.To) || inside(m.From, m.To) {
			return fmt.Errorf("目标路径无效或未变化：%s", m.To)
		}
		info, err := os.Lstat(m.From)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("不是目录：%s", m.From)
		}
		for _, prev := range moves[:i] {
			if inside(m.From, prev.From) || inside(prev.From, m.From) || inside(m.To, prev.To) || inside(prev.To, m.To) || inside(m.From, prev.To) || inside(prev.From, m.To) {
				return fmt.Errorf("目录冲突：%s", m.To)
			}
		}
		for p := m.To; p != base; p = filepath.Dir(p) {
			st, err := os.Lstat(p)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return err
			}
			if p == m.To || !st.IsDir() {
				return fmt.Errorf("目标已存在或路径冲突：%s", p)
			}
		}
	}
	return nil
}

func Apply(moves []Move) (int, error) {
	if err := Check(moves); err != nil {
		return 0, err
	}
	for i, m := range moves {
		if err := os.MkdirAll(filepath.Dir(m.To), 0755); err != nil {
			return i, err
		}
		if err := os.Rename(m.From, m.To); err != nil {
			return i, err
		}
	}
	return len(moves), nil
}
