package password

import "testing"

func TestHashAndVerify(t *testing.T) {
	t.Parallel()

	encodedHash, err := Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if encodedHash == "correct horse battery staple" {
		t.Fatal("Hash() returned plaintext password")
	}

	match, err := Verify("correct horse battery staple", encodedHash)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if !match {
		t.Fatal("Verify() = false, want true")
	}

	match, err = Verify("incorrect password", encodedHash)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if match {
		t.Fatal("Verify() = true, want false")
	}
}

func TestHashRejectsEmptyPassword(t *testing.T) {
	t.Parallel()

	if _, err := Hash(""); err == nil {
		t.Fatal("Hash(\"\") error = nil, want error")
	}
}

func TestVerifyRejectsMalformedHash(t *testing.T) {
	t.Parallel()

	if _, err := Verify("password", "not-a-hash"); err == nil {
		t.Fatal("Verify() error = nil, want error")
	}
}
