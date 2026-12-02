package serverpackets

import (
	"bytes"
	"errors"
	"testing"
)

// TestFrameAuthLoginFail checks the framed and unframed builders agree; the
// bytes are pinned by the AuthLoginFail row of testdata/packets.golden.
func TestFrameAuthLoginFail(t *testing.T) {
	frame := FrameAuthLoginFail(LoginFailSystemErrorTryLater)
	defer frame.Release()

	payload := EncodeAuthLoginFail(LoginFailSystemErrorTryLater)
	if !bytes.Equal(frame.Bytes()[2:], payload) {
		t.Fatalf("framed payload = % X, want EncodeAuthLoginFail output % X", frame.Bytes()[2:], payload)
	}
}

func TestFrameNewCharacterSuccessErrorReturnsNoFrame(t *testing.T) {
	errMissing := errors.New("profession not loaded")
	resolved := 0
	frame, err := FrameNewCharacterSuccess(func(id int) (CreationClass, error) {
		if id != 0 {
			return CreationClass{}, errMissing
		}
		resolved++
		return CreationClass{STR: 1, DEX: 2, CON: 3, INT: 4, WIT: 5, MEN: 6}, nil
	})
	if !errors.Is(err, errMissing) {
		t.Fatalf("FrameNewCharacterSuccess err = %v, want the lookup error for a missing profession", err)
	}
	if resolved != 2 {
		t.Errorf("resolved %d rows before the failure, want both Human Fighter rows", resolved)
	}
	frame.Release()
	if frame.Bytes() != nil {
		t.Errorf("frame.Bytes() = % X, want nil", frame.Bytes())
	}
}
