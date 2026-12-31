package Robert

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
)

func (e *Engine) LoadLevel(directory, filename string) ([]int, []int, []int, []int, int, error) {
	fullPath := filepath.Join(directory, filename)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, nil, nil, nil, 0, fmt.Errorf("%s not found: %s", filename, fullPath)
	}
	pos := 0
	t1, pos, err := unpackTable(content, pos)
	if err != nil {
		return nil, nil, nil, nil, 0, err
	}
	t2, pos, err := unpackTable(content, pos)
	if err != nil {
		return nil, nil, nil, nil, 0, err
	}
	t3, pos, err := unpackTable(content, pos)
	if err != nil {
		return nil, nil, nil, nil, 0, err
	}
	// 4th table (collision layer) — absent in old 3-layer files
	t4 := []int{}
	if len(content)-pos > 4 {
		t4, pos, err = unpackTable(content, pos)
		if err != nil {
			return nil, nil, nil, nil, 0, err
		}
	}
	extraInt := 0
	if len(content)-pos >= 4 {
		extraInt = int(int32(binary.LittleEndian.Uint32(content[pos : pos+4])))
	}

	return t1, t2, t3, t4, extraInt, nil
}

func unpackTable(content []byte, pos int) ([]int, int, error) {
	if pos+4 > len(content) {
		return nil, pos, fmt.Errorf("unexpected end of file")
	}
	n := int(int32(binary.LittleEndian.Uint32(content[pos : pos+4])))
	pos += 4
	if pos+n*4 > len(content) {
		return nil, pos, fmt.Errorf("unexpected end of file")
	}
	table := make([]int, n)
	for i := 0; i < n; i++ {
		table[i] = int(int32(binary.LittleEndian.Uint32(content[pos : pos+4])))
		pos += 4
	}
	return table, pos, nil
}
