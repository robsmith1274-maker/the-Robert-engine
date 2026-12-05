package Robert

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"strings"
)

func (e *Engine) LoadLevel(directory, filename string) ([]float64, []float64, []float64, int, error) {
	if !strings.HasSuffix(directory, "/") && !strings.HasSuffix(directory, "\\") {
		directory += "/"
	}
	fullPath := directory + filename

	content, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, nil, nil, 0, fmt.Errorf("%s not found: %s", filename, fullPath)
	}

	pos := 0
	t1, pos, err := unpackTable(content, pos)
	if err != nil {
		return nil, nil, nil, 0, err
	}
	t2, pos, err := unpackTable(content, pos)
	if err != nil {
		return nil, nil, nil, 0, err
	}
	t3, pos, err := unpackTable(content, pos)
	if err != nil {
		return nil, nil, nil, 0, err
	}

	extraInt := 0
	if len(content)-pos >= 4 {
		extraInt = int(int32(binary.LittleEndian.Uint32(content[pos : pos+4])))
	}

	return t1, t2, t3, extraInt, nil
}

func unpackTable(content []byte, pos int) ([]float64, int, error) {
	if pos+4 > len(content) {
		return nil, 0, fmt.Errorf("not enough data for table count at offset %d", pos)
	}
	n := int(int32(binary.LittleEndian.Uint32(content[pos : pos+4])))
	pos += 4

	data := make([]float64, n)
	for i := 0; i < n; i++ {
		if pos+8 > len(content) {
			return nil, 0, fmt.Errorf("not enough data for table element %d", i)
		}
		data[i] = math.Float64frombits(binary.LittleEndian.Uint64(content[pos : pos+8]))
		pos += 8
	}
	return data, pos, nil
}
