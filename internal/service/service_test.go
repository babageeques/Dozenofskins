package service

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/overtheskins/overtheskins/internal/skin"
	_ "github.com/overtheskins/overtheskins/internal/provider/all"
)

func TestOrder(t *testing.T) {
	s, err := New([]string{"mojang", "elyby", "skmedix", "tlauncher", "drasl", "blessingskin", "littleskin"})
	if err != nil {
		t.Fatal(err)
	}
	o, ok := s.Order("23")
	if !ok || len(o) != 7 || o[0].Name() != "elyby" || o[1].Name() != "tlauncher" || o[2].Name() != "mojang" {
		t.Fatalf("bad order %v %v", o, ok)
	}
	for _, bad := range []string{"11", "9", "a"} {
		if _, ok := s.Order(bad); ok {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestResultCost(t *testing.T) {
	if c := resultCost(Result{Status: NotFound}); c != 1 {
		t.Fatalf("not-found cost=%d", c)
	}
	small, err := skin.Decode(mkTestPNG(64, 64), false)
	if err != nil {
		t.Fatal(err)
	}
	if c := resultCost(Result{Status: Found, Skin: small}); c < 16*1024 {
		t.Fatalf("64x64 cost too small: %d", c)
	}
	hd, err := skin.Decode(mkTestPNG(1024, 512), false)
	if err != nil {
		t.Fatal(err)
	}
	c := resultCost(Result{Status: Found, Skin: hd})
	if c < 2*1024*1024 || c > 8*1024*1024 {
		t.Fatalf("hd cost=%d", c)
	}
}

func TestResultCacheByteBudget(t *testing.T) {
	rc := newResultCache(64 << 20) // 8 MiB per shard, enough for 1024x512 entries
	for i := 0; i < 40; i++ {
		sk, err := skin.Decode(mkTestPNG(1024, 512), false)
		if err != nil {
			t.Fatal(err)
		}
		rc.Set(fmt.Sprintf("k%d", i), Result{Status: Found, Skin: sk}, time.Minute)
	}
	present := 0
	for i := 0; i < 40; i++ {
		if _, ok := rc.Get(fmt.Sprintf("k%d", i)); ok {
			present++
		}
	}
	if present == 40 {
		t.Fatalf("expected byte budget to evict some entries")
	}
	if _, ok := rc.Get("k39"); !ok {
		t.Fatalf("newest HD entry should remain")
	}
}

func mkTestPNG(w, h int) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	state := uint64(7)
	for i := range img.Pix {
		state = state*6364136223846793005 + 1
		img.Pix[i] = byte(state >> 24)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}
