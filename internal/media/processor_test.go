package media

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestResizeDown(t *testing.T) {
	// 1. Oversized image: 1600x1200
	oversized := image.NewRGBA(image.Rect(0, 0, 1600, 1200))
	resized := ResizeDown(oversized, 1000)

	if resized.Bounds().Dx() != 1000 {
		t.Errorf("expected width 1000, got %d", resized.Bounds().Dx())
	}
	if resized.Bounds().Dy() != 750 {
		t.Errorf("expected height 750 (preserving 4:3 aspect ratio), got %d", resized.Bounds().Dy())
	}

	// 2. Normal image: 800x600 (below max width)
	normal := image.NewRGBA(image.Rect(0, 0, 800, 600))
	notResized := ResizeDown(normal, 1000)

	if notResized.Bounds().Dx() != 800 || notResized.Bounds().Dy() != 600 {
		t.Errorf("expected dimensions 800x600 to be preserved, got %dx%d", notResized.Bounds().Dx(), notResized.Bounds().Dy())
	}
}

func TestApplyRisographHalftone(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 200, 200))
	// Create gradient from white (x=0, y=0) to black (x=199, y=199)
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			// (0,0) is 255 (white highlight), (199, 199) is 0 (black shadow)
			val := uint8(255 - (x+y)*255/400)
			src.SetRGBA(x, y, color.RGBA{R: val, G: val, B: val, A: 255})
		}
	}

	riso := ApplyRisographHalftone(src)

	if riso.Bounds().Dx() != 200 || riso.Bounds().Dy() != 200 {
		t.Fatalf("expected dimensions 200x200, got %dx%d", riso.Bounds().Dx(), riso.Bounds().Dy())
	}

	// In the top-left highlight corner (x=0, y=0), pixel should match PaperBase (#F3ECE0)
	tl := riso.RGBAAt(0, 0)
	if tl.R != PaperBase.R || tl.G != PaperBase.G || tl.B != PaperBase.B {
		t.Errorf("top-left highlight expected PaperBase %+v, got %+v", PaperBase, tl)
	}

	// In the bottom-right shadow corner (x=199, y=199), pixel should have ink applied (darker than paper)
	br := riso.RGBAAt(199, 199)
	if br.R >= PaperBase.R && br.G >= PaperBase.G && br.B >= PaperBase.B {
		t.Errorf("bottom-right shadow expected ink absorption, got %+v", br)
	}
}

func TestProcessImagesEndToEnd(t *testing.T) {
	srcDir := filepath.Join(t.TempDir(), "src")
	dstDir := filepath.Join(t.TempDir(), "dst")

	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}

	// 1. Create oversized standard image (1400x700 JPEG)
	photo := image.NewRGBA(image.Rect(0, 0, 1400, 700))
	photoPath := filepath.Join(srcDir, "photo.jpg")
	pf, err := os.Create(photoPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(pf, photo, nil); err != nil {
		t.Fatal(err)
	}
	pf.Close()

	// 2. Create oversized Risograph image (1200x800 JPEG with .riso. tag)
	riso := image.NewRGBA(image.Rect(0, 0, 1200, 800))
	risoPath := filepath.Join(srcDir, "diagram.RISO.jpeg")
	rf, err := os.Create(risoPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(rf, riso, nil); err != nil {
		t.Fatal(err)
	}
	rf.Close()

	// Process all images
	if err := ProcessImages(srcDir, dstDir); err != nil {
		t.Fatalf("ProcessImages failed: %v", err)
	}

	// Verify standard photo was scaled to 1000x500
	outPhotoPath := filepath.Join(dstDir, "photo.jpg")
	opf, err := os.Open(outPhotoPath)
	if err != nil {
		t.Fatalf("missing processed photo at %q: %v", outPhotoPath, err)
	}
	photoDecoded, err := jpeg.Decode(opf)
	opf.Close()
	if err != nil {
		t.Fatalf("failed to decode processed photo: %v", err)
	}
	if photoDecoded.Bounds().Dx() != 1000 || photoDecoded.Bounds().Dy() != 500 {
		t.Errorf("expected photo scaled to 1000x500, got %dx%d", photoDecoded.Bounds().Dx(), photoDecoded.Bounds().Dy())
	}

	// Verify .riso. image was converted to .riso.png and scaled to 1000x667
	outRisoPNG := filepath.Join(dstDir, "diagram.riso.png")
	orf, err := os.Open(outRisoPNG)
	if err != nil {
		t.Fatalf("missing processed riso PNG at %q: %v", outRisoPNG, err)
	}
	risoDecoded, err := png.Decode(orf)
	orf.Close()
	if err != nil {
		t.Fatalf("failed to decode processed riso PNG: %v", err)
	}
	if risoDecoded.Bounds().Dx() != 1000 || risoDecoded.Bounds().Dy() != 667 {
		t.Errorf("expected riso scaled to 1000x667, got %dx%d", risoDecoded.Bounds().Dx(), risoDecoded.Bounds().Dy())
	}

	// Verify original .riso.jpeg was not copied into dst
	unconverted := filepath.Join(dstDir, "diagram.RISO.jpeg")
	if _, err := os.Stat(unconverted); err == nil {
		t.Errorf("raw unconverted .riso.jpeg should not exist in dstDir")
	}
}

func TestEnsureSpecimens(t *testing.T) {
	tempDir := t.TempDir()
	imagesDir := filepath.Join(tempDir, "images")

	if err := EnsureSpecimens(imagesDir); err != nil {
		t.Fatalf("EnsureSpecimens failed: %v", err)
	}

	specimens := []string{
		"armillary.riso.png",
		"monograph.riso.png",
		"elevation.riso.png",
	}

	for _, spec := range specimens {
		p := filepath.Join(imagesDir, "specimens", spec)
		if _, err := os.Stat(p); os.IsNotExist(err) {
			t.Errorf("missing expected specimen at %q", p)
		}
	}
}
