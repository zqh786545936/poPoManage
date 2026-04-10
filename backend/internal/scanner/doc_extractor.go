package scanner

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"unicode/utf16"

	"golang.org/x/text/encoding/charmap"
)

const (
	compoundFileHeaderSize = 512
	compoundMiniCutoff     = 4096
	compoundEndOfChain     = 0xFFFFFFFE
	compoundFreeSector     = 0xFFFFFFFF
	compoundFatSector      = 0xFFFFFFFD
	compoundDifatSector    = 0xFFFFFFFC
)

type compoundFile struct {
	data           []byte
	sectorSize     int
	miniSectorSize int
	miniCutoff     uint32
	fat            []uint32
	miniFat        []uint32
	directory      []compoundDirectoryEntry
	rootEntry      *compoundDirectoryEntry
	miniStream     []byte
}

type compoundDirectoryEntry struct {
	Name      string
	ObjectTyp byte
	Start     uint32
	Size      uint64
}

type docPiece struct {
	CharStart    uint32
	CharEnd      uint32
	FileOffset   int
	IsCompressed bool
}

func extractDOC(filePath string) (string, error) {
	cfb, err := openCompoundFile(filePath)
	if err != nil {
		return "", err
	}

	wordDocument, err := cfb.stream("WordDocument")
	if err != nil {
		return "", err
	}
	if len(wordDocument) < 32 {
		return "", ErrCorruptDocument
	}

	flags := binary.LittleEndian.Uint16(wordDocument[10:12])
	if flags&0x0100 != 0 {
		return "", ErrEncryptedDocument
	}

	tableNames := []string{"0Table", "1Table"}
	if flags&0x0200 != 0 {
		tableNames = []string{"1Table", "0Table"}
	}

	var lastErr error
	for _, tableName := range tableNames {
		tableStream, streamErr := cfb.stream(tableName)
		if streamErr != nil {
			lastErr = streamErr
			continue
		}

		text, extractErr := extractTextFromWordStreams(wordDocument, tableStream)
		if extractErr == nil {
			return text, nil
		}
		lastErr = extractErr
	}

	if lastErr != nil {
		return "", lastErr
	}
	return "", ErrCorruptDocument
}

func openCompoundFile(filePath string) (*compoundFile, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	if len(data) < compoundFileHeaderSize {
		return nil, ErrCorruptDocument
	}

	if !strings.EqualFold(fmt.Sprintf("%x", data[:8]), "d0cf11e0a1b11ae1") {
		return nil, ErrCorruptDocument
	}

	sectorShift := binary.LittleEndian.Uint16(data[30:32])
	miniSectorShift := binary.LittleEndian.Uint16(data[32:34])
	sectorSize := 1 << sectorShift
	miniSectorSize := 1 << miniSectorShift
	if sectorSize <= 0 || miniSectorSize <= 0 {
		return nil, ErrCorruptDocument
	}

	cfb := &compoundFile{
		data:           data,
		sectorSize:     sectorSize,
		miniSectorSize: miniSectorSize,
		miniCutoff:     binary.LittleEndian.Uint32(data[56:60]),
	}

	fatSectors, err := cfb.readDIFAT()
	if err != nil {
		return nil, err
	}
	cfb.fat, err = cfb.readFAT(fatSectors)
	if err != nil {
		return nil, err
	}

	firstDirSector := binary.LittleEndian.Uint32(data[48:52])
	directoryBytes, err := cfb.readSectorChain(firstDirSector, cfb.fat, -1, sectorSize)
	if err != nil {
		return nil, err
	}
	cfb.directory, err = parseDirectory(directoryBytes)
	if err != nil {
		return nil, err
	}

	for index := range cfb.directory {
		if cfb.directory[index].ObjectTyp == 5 {
			cfb.rootEntry = &cfb.directory[index]
			break
		}
	}
	if cfb.rootEntry == nil {
		return nil, ErrCorruptDocument
	}

	firstMiniFATSector := binary.LittleEndian.Uint32(data[60:64])
	miniFATBytes, err := cfb.readSectorChain(firstMiniFATSector, cfb.fat, -1, sectorSize)
	if err == nil {
		cfb.miniFat = decodeUint32Table(miniFATBytes)
	}

	cfb.miniStream, err = cfb.readRegularStream(cfb.rootEntry.Start, cfb.rootEntry.Size)
	if err != nil {
		return nil, err
	}

	return cfb, nil
}

func (cfb *compoundFile) readDIFAT() ([]uint32, error) {
	count := int(binary.LittleEndian.Uint32(cfb.data[44:48]))
	difat := make([]uint32, 0, count)
	for offset := 76; offset < compoundFileHeaderSize && len(difat) < count; offset += 4 {
		sector := binary.LittleEndian.Uint32(cfb.data[offset : offset+4])
		if sector != compoundFreeSector {
			difat = append(difat, sector)
		}
	}

	nextSector := binary.LittleEndian.Uint32(cfb.data[68:72])
	for nextSector != compoundEndOfChain && nextSector != compoundFreeSector {
		sectorData, err := cfb.readSector(nextSector)
		if err != nil {
			return nil, err
		}
		entryCount := cfb.sectorSize/4 - 1
		for index := 0; index < entryCount && len(difat) < count; index++ {
			sector := binary.LittleEndian.Uint32(sectorData[index*4 : index*4+4])
			if sector != compoundFreeSector {
				difat = append(difat, sector)
			}
		}
		nextSector = binary.LittleEndian.Uint32(sectorData[cfb.sectorSize-4 : cfb.sectorSize])
	}

	return difat, nil
}

func (cfb *compoundFile) readFAT(sectors []uint32) ([]uint32, error) {
	fat := make([]uint32, 0, len(sectors)*cfb.sectorSize/4)
	for _, sectorIndex := range sectors {
		sectorData, err := cfb.readSector(sectorIndex)
		if err != nil {
			return nil, err
		}
		fat = append(fat, decodeUint32Table(sectorData)...)
	}
	return fat, nil
}

func (cfb *compoundFile) readSector(sector uint32) ([]byte, error) {
	offset := compoundFileHeaderSize + int(sector)*cfb.sectorSize
	if offset < 0 || offset+cfb.sectorSize > len(cfb.data) {
		return nil, ErrCorruptDocument
	}
	return cfb.data[offset : offset+cfb.sectorSize], nil
}

func (cfb *compoundFile) readSectorChain(start uint32, table []uint32, expectedSize int64, chunkSize int) ([]byte, error) {
	if start == compoundEndOfChain || start == compoundFreeSector {
		return nil, nil
	}

	visited := map[uint32]struct{}{}
	buffer := make([]byte, 0)
	current := start
	for current != compoundEndOfChain && current != compoundFreeSector {
		if _, ok := visited[current]; ok {
			return nil, ErrCorruptDocument
		}
		visited[current] = struct{}{}

		if int(current) >= len(table) && chunkSize == cfb.sectorSize {
			return nil, ErrCorruptDocument
		}

		var chunk []byte
		if chunkSize == cfb.sectorSize {
			sectorData, err := cfb.readSector(current)
			if err != nil {
				return nil, err
			}
			chunk = sectorData
		} else {
			offset := int(current) * chunkSize
			if offset < 0 || offset+chunkSize > len(cfb.miniStream) {
				return nil, ErrCorruptDocument
			}
			chunk = cfb.miniStream[offset : offset+chunkSize]
		}

		buffer = append(buffer, chunk...)
		if expectedSize >= 0 && int64(len(buffer)) >= expectedSize {
			break
		}

		if int(current) >= len(table) {
			return nil, ErrCorruptDocument
		}
		current = table[current]
	}

	if expectedSize >= 0 && int64(len(buffer)) > expectedSize {
		buffer = buffer[:expectedSize]
	}
	return buffer, nil
}

func parseDirectory(data []byte) ([]compoundDirectoryEntry, error) {
	if len(data)%128 != 0 {
		return nil, ErrCorruptDocument
	}

	entries := make([]compoundDirectoryEntry, 0, len(data)/128)
	for offset := 0; offset < len(data); offset += 128 {
		entry := data[offset : offset+128]
		nameLength := int(binary.LittleEndian.Uint16(entry[64:66]))
		if nameLength < 2 || nameLength > 64 {
			continue
		}

		nameBytes := entry[:nameLength-2]
		nameRunes := make([]uint16, 0, len(nameBytes)/2)
		for index := 0; index+1 < len(nameBytes); index += 2 {
			nameRunes = append(nameRunes, binary.LittleEndian.Uint16(nameBytes[index:index+2]))
		}

		entries = append(entries, compoundDirectoryEntry{
			Name:      string(utf16.Decode(nameRunes)),
			ObjectTyp: entry[66],
			Start:     binary.LittleEndian.Uint32(entry[116:120]),
			Size:      binary.LittleEndian.Uint64(entry[120:128]),
		})
	}

	return entries, nil
}

func (cfb *compoundFile) stream(name string) ([]byte, error) {
	for _, entry := range cfb.directory {
		if entry.ObjectTyp != 2 || entry.Name != name {
			continue
		}
		if entry.Size < uint64(cfb.miniCutoff) {
			return cfb.readMiniStream(entry.Start, entry.Size)
		}
		return cfb.readRegularStream(entry.Start, entry.Size)
	}
	return nil, fmt.Errorf("%w: missing stream %s", ErrCorruptDocument, name)
}

func (cfb *compoundFile) readRegularStream(start uint32, size uint64) ([]byte, error) {
	return cfb.readSectorChain(start, cfb.fat, int64(size), cfb.sectorSize)
}

func (cfb *compoundFile) readMiniStream(start uint32, size uint64) ([]byte, error) {
	if len(cfb.miniFat) == 0 {
		return nil, ErrCorruptDocument
	}
	return cfb.readSectorChain(start, cfb.miniFat, int64(size), cfb.miniSectorSize)
}

func decodeUint32Table(data []byte) []uint32 {
	values := make([]uint32, 0, len(data)/4)
	for offset := 0; offset+4 <= len(data); offset += 4 {
		values = append(values, binary.LittleEndian.Uint32(data[offset:offset+4]))
	}
	return values
}

func extractTextFromWordStreams(wordDocument []byte, tableStream []byte) (string, error) {
	pieces, err := findDocPieces(wordDocument, tableStream)
	if err != nil {
		return "", err
	}

	var builder strings.Builder
	for _, piece := range pieces {
		text, decodeErr := decodeDocPiece(wordDocument, piece)
		if decodeErr != nil {
			return "", decodeErr
		}
		builder.WriteString(text)
	}

	text := normalizeExtractedText(builder.String())
	if text == "" {
		return "", ErrNoTextLayer
	}
	if readableTextScore(text) <= 0 {
		return "", ErrNoTextLayer
	}
	return text, nil
}

func findDocPieces(wordDocument []byte, tableStream []byte) ([]docPiece, error) {
	type candidate struct {
		pieces []docPiece
		score  int
	}

	var best candidate
	for offset := 0; offset+5 <= len(tableStream); offset++ {
		if tableStream[offset] != 0x02 {
			continue
		}

		size := int(binary.LittleEndian.Uint32(tableStream[offset+1 : offset+5]))
		if size < 4 || offset+5+size > len(tableStream) || (size-4)%12 != 0 {
			continue
		}

		clxt := tableStream[offset+5 : offset+5+size]
		pieces, score, err := parsePieceTable(wordDocument, clxt)
		if err != nil {
			continue
		}
		if score > best.score {
			best = candidate{pieces: pieces, score: score}
		}
	}

	if len(best.pieces) == 0 {
		return nil, ErrCorruptDocument
	}
	return best.pieces, nil
}

func parsePieceTable(wordDocument []byte, clxt []byte) ([]docPiece, int, error) {
	pieceCount := (len(clxt) - 4) / 12
	if pieceCount <= 0 {
		return nil, 0, ErrCorruptDocument
	}

	cpCount := pieceCount + 1
	if len(clxt) < cpCount*4+pieceCount*8 {
		return nil, 0, ErrCorruptDocument
	}

	cps := make([]uint32, cpCount)
	for index := 0; index < cpCount; index++ {
		cps[index] = binary.LittleEndian.Uint32(clxt[index*4 : index*4+4])
		if index > 0 && cps[index] < cps[index-1] {
			return nil, 0, ErrCorruptDocument
		}
	}

	pieces := make([]docPiece, 0, pieceCount)
	score := 0
	for index := 0; index < pieceCount; index++ {
		pcdOffset := cpCount*4 + index*8
		pcd := clxt[pcdOffset : pcdOffset+8]
		fcCompressed := binary.LittleEndian.Uint32(pcd[2:6])
		isCompressed := fcCompressed&0x40000000 != 0
		fileOffset := int(fcCompressed & 0x3FFFFFFF)
		if isCompressed {
			fileOffset /= 2
		}

		charCount := int(cps[index+1] - cps[index])
		if charCount < 0 {
			return nil, 0, ErrCorruptDocument
		}

		byteLength := charCount
		if !isCompressed {
			byteLength *= 2
		}
		if fileOffset < 0 || fileOffset+byteLength > len(wordDocument) {
			return nil, 0, ErrCorruptDocument
		}

		pieces = append(pieces, docPiece{
			CharStart:    cps[index],
			CharEnd:      cps[index+1],
			FileOffset:   fileOffset,
			IsCompressed: isCompressed,
		})
		score += charCount
		if !isCompressed {
			score += charCount
		}
	}

	return pieces, score, nil
}

func decodeDocPiece(wordDocument []byte, piece docPiece) (string, error) {
	charCount := int(piece.CharEnd - piece.CharStart)
	if charCount == 0 {
		return "", nil
	}

	if piece.IsCompressed {
		end := piece.FileOffset + charCount
		if end > len(wordDocument) {
			return "", ErrCorruptDocument
		}
		return decodeCompressedPiece(wordDocument[piece.FileOffset:end]), nil
	}

	end := piece.FileOffset + charCount*2
	if end > len(wordDocument) {
		return "", ErrCorruptDocument
	}

	raw := wordDocument[piece.FileOffset:end]
	values := make([]uint16, 0, len(raw)/2)
	for index := 0; index+1 < len(raw); index += 2 {
		values = append(values, binary.LittleEndian.Uint16(raw[index:index+2]))
	}
	return string(utf16.Decode(values)), nil
}

func decodeCompressedPiece(raw []byte) string {
	decoded, err := charmap.Windows1252.NewDecoder().Bytes(raw)
	if err != nil {
		return string(raw)
	}
	return string(decoded)
}
