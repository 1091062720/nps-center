package crypto

import "testing"

func TestEncryptDecryptRoundTrip(t *testing.T) {
	dir := t.TempDir()
	box, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatalf("LoadOrCreate: %v", err)
	}
	secret := "my-ssh-password-!@#"
	enc, err := box.Encrypt(secret)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if enc == secret || enc == "" {
		t.Fatalf("expected encrypted text, got %q", enc)
	}
	dec, err := box.Decrypt(enc)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if dec != secret {
		t.Fatalf("got %q want %q", dec, secret)
	}
	// Reload from disk and verify key persisted
	box2, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatalf("reload LoadOrCreate: %v", err)
	}
	dec2, err := box2.Decrypt(enc)
	if err != nil || dec2 != secret {
		t.Fatalf("reload decrypt failed: %v %q", err, dec2)
	}
}
