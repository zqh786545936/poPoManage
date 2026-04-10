package scanner

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"slices"
	"strings"
)

func extractDOCX(filePath string) (string, error) {
	reader, err := zip.OpenReader(filePath)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrCorruptDocument, err)
	}
	defer reader.Close()

	partNames := make([]string, 0, 8)
	for _, file := range reader.File {
		if file.Name == "word/document.xml" ||
			strings.HasPrefix(file.Name, "word/header") ||
			strings.HasPrefix(file.Name, "word/footer") {
			partNames = append(partNames, file.Name)
		}
	}
	if len(partNames) == 0 {
		return "", ErrCorruptDocument
	}

	slices.Sort(partNames)

	var builder strings.Builder
	for _, partName := range partNames {
		if err := appendDOCXPartText(&builder, reader.File, partName); err != nil {
			return "", err
		}
		builder.WriteString("\n")
	}

	text := normalizeExtractedText(builder.String())
	if text == "" {
		return "", ErrNoTextLayer
	}
	return text, nil
}

func appendDOCXPartText(builder *strings.Builder, files []*zip.File, partName string) error {
	var target *zip.File
	for _, file := range files {
		if file.Name == partName {
			target = file
			break
		}
	}
	if target == nil {
		return fmt.Errorf("%w: missing %s", ErrCorruptDocument, partName)
	}

	reader, err := target.Open()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrCorruptDocument, err)
	}
	defer reader.Close()

	decoder := xml.NewDecoder(reader)
	for {
		token, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("%w: %v", ErrCorruptDocument, err)
		}

		switch value := token.(type) {
		case xml.StartElement:
			switch value.Name.Local {
			case "tab":
				builder.WriteRune('\t')
			case "br", "cr":
				builder.WriteRune('\n')
			}
		case xml.EndElement:
			switch value.Name.Local {
			case "p", "tr":
				builder.WriteRune('\n')
			}
		case xml.CharData:
			builder.WriteString(string(value))
		}
	}
}
