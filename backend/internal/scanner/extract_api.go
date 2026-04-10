package scanner

import "context"

func ExtractText(ctx context.Context, filePath string) (ExtractResult, error) {
	return extractTextFromFile(ctx, filePath)
}
