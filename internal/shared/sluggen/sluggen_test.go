package sluggen

import "testing"

func TestGenerateUniqueReturnsFiveDigitCandidateAfterCollision(t *testing.T) {
	calls := 0
	slug, err := GenerateUnique(func(candidate string) (int64, error) {
		calls++
		if len(candidate) != 5 {
			t.Fatalf("candidate = %q, want 5 digits", candidate)
		}
		if calls == 1 {
			return 1, nil
		}
		return 0, nil
	})
	if err != nil {
		t.Fatalf("GenerateUnique() error = %v", err)
	}
	if len(slug) != 5 {
		t.Fatalf("slug = %q, want 5 digits", slug)
	}
	if calls != 2 {
		t.Fatalf("check calls = %d, want 2", calls)
	}
}

func TestGenerateUniqueExhaustsAllWidths(t *testing.T) {
	calls := 0
	_, err := GenerateUnique(func(string) (int64, error) {
		calls++
		return 1, nil
	})
	if err != ErrExhausted {
		t.Fatalf("GenerateUnique() error = %v, want ErrExhausted", err)
	}
	if calls != (maxDigits-startDigits+1)*attemptsPerWidth {
		t.Fatalf("check calls = %d", calls)
	}
}

func TestGenerateUniqueRejectsNilChecker(t *testing.T) {
	if _, err := GenerateUnique(nil); err != ErrExhausted {
		t.Fatalf("GenerateUnique(nil) error = %v, want ErrExhausted", err)
	}
}
