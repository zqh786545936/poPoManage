package services

import (
	"path/filepath"
	"testing"
)

func TestBuildVocabularyAudioPublicURLFromRootReturnsHTTPPath(t *testing.T) {
	t.Parallel()

	root := filepath.Join("C:", "repo", "backend", "storage", "audio", "vocabulary")
	storagePath := filepath.Join(root, "entry_12", "word_us.wav")

	got := buildVocabularyAudioPublicURLFromRoot(storagePath, root)
	want := "/api/vocabulary/audio/entry_12/word_us.wav"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildVocabularyAudioPublicURLFromRootRejectsPathsOutsideRoot(t *testing.T) {
	t.Parallel()

	root := filepath.Join("C:", "repo", "backend", "storage", "audio", "vocabulary")
	storagePath := filepath.Join("C:", "repo", "backend", "storage", "audio", "other", "word_us.wav")

	got := buildVocabularyAudioPublicURLFromRoot(storagePath, root)
	if got != "" {
		t.Fatalf("expected empty URL for path outside root, got %q", got)
	}
}
