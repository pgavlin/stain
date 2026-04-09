package stain

import (
	"bytes"
	"testing"
)

func TestBlock_ZeroValue(t *testing.T) {
	var b Block
	if b.Width() != 0 {
		t.Errorf("zero Block.Width() = %d, want 0", b.Width())
	}
	if b.Height() != 0 {
		t.Errorf("zero Block.Height() = %d, want 0", b.Height())
	}
	if got := b.String(); got != "" {
		t.Errorf("zero Block.String() = %q, want %q", got, "")
	}
	if got := b.Bytes(); got != nil {
		t.Errorf("zero Block.Bytes() = %v, want nil", got)
	}
}

func TestBlock_WriteTo(t *testing.T) {
	var b Block
	var buf bytes.Buffer
	n, err := b.WriteTo(&buf)
	if err != nil {
		t.Fatalf("WriteTo error: %v", err)
	}
	if n != 0 {
		t.Errorf("WriteTo n = %d, want 0", n)
	}
	if buf.Len() != 0 {
		t.Errorf("WriteTo wrote %d bytes, want 0", buf.Len())
	}
}

func TestBlock_Reset(t *testing.T) {
	var b Block
	b.Reset() // should not panic on zero value
	if b.Width() != 0 || b.Height() != 0 {
		t.Errorf("after Reset on zero Block, want all zeros")
	}
}
