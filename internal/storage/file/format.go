package file

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"sort"

	"github.com/kirillshkro/gophkeeper/internal/storage/format"
)

// jsonRecord is one entry of the JSON file format: the item id and the
// base64-encoded encrypted item.
type jsonRecord struct {
	ID     string `json:"id"`
	Cipher string `json:"cipher"`
}

// serializeFile serializes items to the file format.
func serializeFile(f format.Format, items map[string][]byte) ([]byte, error) {
	switch f {
	case format.FormatJSON:
		return serializeJSON(items)
	case format.FormatBinary:
		return serializeBinary(items)
	default:
		return nil, format.ErrConfigInvalid
	}
}

// parseFile parses the file content in the given format. It returns
// ErrCorruptData when the content is invalid.
func parseFile(f format.Format, data []byte) (map[string][]byte, error) {
	switch f {
	case format.FormatJSON:
		return parseJSON(data)
	case format.FormatBinary:
		return parseBinary(data)
	default:
		return nil, format.ErrConfigInvalid
	}
}

// serializeJSON serializes items to the JSON format with stable (sorted)
// order.
func serializeJSON(items map[string][]byte) ([]byte, error) {
	records := make([]jsonRecord, 0, len(items))
	for id, cipher := range items {
		records = append(records, jsonRecord{ID: id, Cipher: base64.StdEncoding.EncodeToString(cipher)})
	}
	sort.Slice(records, func(i, j int) bool { return records[i].ID < records[j].ID })
	return json.Marshal(records)
}

// parseJSON parses the JSON format. It returns ErrCorruptData when the
// content is invalid.
func parseJSON(data []byte) (map[string][]byte, error) {
	var records []jsonRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, format.ErrCorruptData
	}
	items := make(map[string][]byte, len(records))
	for _, r := range records {
		cipher, err := base64.StdEncoding.DecodeString(r.Cipher)
		if err != nil {
			return nil, format.ErrCorruptData
		}
		items[r.ID] = cipher
	}
	return items, nil
}

// serializeBinary serializes items to the binary format: a 4-byte count,
// then for each item a 4-byte id length, the id, a 4-byte cipher length and
// the cipher, in sorted id order.
func serializeBinary(items map[string][]byte) ([]byte, error) {
	ids := make([]string, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var buf bytes.Buffer
	var count uint32 = uint32(len(ids))
	binary.Write(&buf, binary.LittleEndian, count)
	for _, id := range ids {
		cipher := items[id]
		binary.Write(&buf, binary.LittleEndian, uint32(len(id)))
		buf.Write([]byte(id))
		binary.Write(&buf, binary.LittleEndian, uint32(len(cipher)))
		buf.Write(cipher)
	}
	return buf.Bytes(), nil
}

// parseBinary parses the binary format. It returns ErrCorruptData when the
// content is invalid.
func parseBinary(data []byte) (map[string][]byte, error) {
	if len(data) < 4 {
		return nil, format.ErrCorruptData
	}
	r := bytes.NewReader(data)
	var count uint32
	if err := binary.Read(r, binary.LittleEndian, &count); err != nil {
		return nil, format.ErrCorruptData
	}
	items := make(map[string][]byte, count)
	for i := uint32(0); i < count; i++ {
		var idLen uint32
		if err := binary.Read(r, binary.LittleEndian, &idLen); err != nil {
			return nil, format.ErrCorruptData
		}
		id := make([]byte, idLen)
		if _, err := io.ReadFull(r, id); err != nil {
			return nil, format.ErrCorruptData
		}
		var cipherLen uint32
		if err := binary.Read(r, binary.LittleEndian, &cipherLen); err != nil {
			return nil, format.ErrCorruptData
		}
		cipher := make([]byte, cipherLen)
		if _, err := io.ReadFull(r, cipher); err != nil {
			return nil, format.ErrCorruptData
		}
		items[string(id)] = cipher
	}
	return items, nil
}
