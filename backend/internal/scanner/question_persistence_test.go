package scanner

import "testing"

func TestExtractQuestionNo(t *testing.T) {
	t.Parallel()

	number, stem := extractQuestionNo("21. What would you like to drink?")
	if number != 21 {
		t.Fatalf("unexpected question number: %d", number)
	}
	if stem != "What would you like to drink?" {
		t.Fatalf("unexpected cleaned stem: %q", stem)
	}
}

func TestSplitAnswerValues(t *testing.T) {
	t.Parallel()

	answers := splitAnswerValues("have, has，Have")
	if len(answers) != 2 {
		t.Fatalf("unexpected answers len: %d", len(answers))
	}
	if answers[0] != "have" || answers[1] != "has" {
		t.Fatalf("unexpected answers: %#v", answers)
	}
}

func TestNormalizeQuestionStemForStorage(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "replace blank parentheses",
			input: "We should (   ) careful when crossing the road.",
			want:  "We should _____ careful when crossing the road.",
		},
		{
			name:  "replace long spaces in middle",
			input: "Taking exercise every day will    fat and make you fit.",
			want:  "Taking exercise every day will _____ fat and make you fit.",
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := normalizeQuestionStemForStorage(testCase.input)
			if got != testCase.want {
				t.Fatalf("normalize mismatch: got %q want %q", got, testCase.want)
			}
		})
	}
}
