package scanner

import "testing"

func TestScanOptionsNormalize(t *testing.T) {
	t.Parallel()

	normalized, err := (ScanOptions{SchoolStage: "小学"}).Normalize()
	if err != nil {
		t.Fatalf("normalize failed: %v", err)
	}
	if normalized.SchoolStage != schoolStagePrimary {
		t.Fatalf("unexpected school stage: %s", normalized.SchoolStage)
	}

	normalized, err = (ScanOptions{}).Normalize()
	if err != nil {
		t.Fatalf("normalize default failed: %v", err)
	}
	if normalized.SchoolStage != schoolStageJunior {
		t.Fatalf("unexpected default school stage: %s", normalized.SchoolStage)
	}

	if _, err := (ScanOptions{SchoolStage: "高中"}).Normalize(); err == nil {
		t.Fatalf("expected invalid school stage error")
	}
}
