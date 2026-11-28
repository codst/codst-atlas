package media

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

// Risograph Palette definitions matching our archival book aesthetic.
var (
	// PaperBase represents aged cotton rag paper (#F3ECE0).
	PaperBase = color.RGBA{R: 0xF3, G: 0xEC, B: 0xE0, A: 0xFF}

	// EspressoInk is our deep shadow ink plate (#241E1A).
	EspressoInk = color.RGBA{R: 0x24, G: 0x1E, B: 0x1A, A: 0xFF}

	// TerracottaInk is our midtone terracotta rust accent ink plate (#B84A27).
	TerracottaInk = color.RGBA{R: 0xB8, G: 0x4A, B: 0x27, A: 0xFF}
)

const (
	// AngleEspresso is the screen rotation angle for the shadow plate (45 degrees).
	AngleEspresso = 45.0 * (math.Pi / 180.0)

	// AngleTerracotta is the screen rotation angle for the midtone plate (15 degrees).
	// A 30-degree difference between screens avoids moiré and yields a classic rosette pattern.
	AngleTerracotta = 15.0 * (math.Pi / 180.0)

	// DotPeriodPixels is the spatial frequency (period in pixels) of the halftone dot cells.
	DotPeriodPixels = 5.0

	// MaxImageWidth is the maximum allowable pixel width for static assets before downscaling.
	MaxImageWidth = 1000

	// JPEGQuality is the target compression factor for standard photographs.
	JPEGQuality = 82
)

// ProcessImages walks srcDir for image files, scales oversized assets down to MaxImageWidth,
// converts *.riso.* images into 2-color Risograph screen prints, and saves them into dstDir.
func ProcessImages(srcDir, dstDir string) error {
	// Ensure sample specimen graphics exist in srcDir if empty or missing.
	if err := EnsureSpecimens(srcDir); err != nil {
		return fmt.Errorf("failed to ensure sample specimens: %w", err)
	}

	return filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			return nil
		}

		relPath, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}

		return processSingleImage(path, relPath, dstDir)
	})
}

// processSingleImage handles reading, resizing, filtering, and writing a single asset.
func processSingleImage(srcPath, relPath, dstDir string) error {
	inFile, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("cannot open image %q: %w", srcPath, err)
	}
	defer inFile.Close()

	img, format, err := image.Decode(inFile)
	if err != nil {
		return fmt.Errorf("cannot decode image %q: %w", srcPath, err)
	}

	// Step 1: Proportional resize if image width exceeds MaxImageWidth.
	img = ResizeDown(img, MaxImageWidth)

	// Step 2: Check for .riso. flag in filename (case-insensitive).
	baseName := filepath.Base(relPath)
	isRiso := strings.Contains(strings.ToLower(baseName), ".riso.")

	if isRiso {
		// Apply 2-color Risograph halftone screen print transformation.
		risoImg := ApplyRisographHalftone(img)

		// Replace extension with .riso.png (normalizing to lowercase for clean web routing)
		dir := filepath.Dir(relPath)
		ext := filepath.Ext(baseName)
		nameWithoutExt := baseName[:len(baseName)-len(ext)]

		var targetName string
		if strings.HasSuffix(strings.ToLower(nameWithoutExt), ".riso") {
			targetName = nameWithoutExt[:len(nameWithoutExt)-5] + ".riso.png"
		} else {
			targetName = strings.ReplaceAll(strings.ToLower(baseName), strings.ToLower(ext), ".png")
		}

		targetPath := filepath.Join(dstDir, dir, targetName)

		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return err
		}

		outF, err := os.Create(targetPath)
		if err != nil {
			return err
		}
		defer outF.Close()

		encoder := png.Encoder{CompressionLevel: png.BestCompression}
		return encoder.Encode(outF, risoImg)
	}

	// Standard image: re-encode maintaining relative structure.
	targetPath := filepath.Join(dstDir, relPath)
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return err
	}

	outF, err := os.Create(targetPath)
	if err != nil {
		return err
	}
	defer outF.Close()

	if format == "png" {
		return png.Encode(outF, img)
	}

	return jpeg.Encode(outF, img, &jpeg.Options{Quality: JPEGQuality})
}

// ResizeDown downscales an image to targetMaxWidth if its width exceeds that bound,
// preserving the original aspect ratio via Catmull-Rom bicubic filtering.
func ResizeDown(img image.Image, targetMaxWidth int) image.Image {
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	if w <= targetMaxWidth {
		return img
	}

	newW := targetMaxWidth
	newH := int(math.Round(float64(h) * float64(targetMaxWidth) / float64(w)))
	if newH < 1 {
		newH = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, bounds, draw.Over, nil)
	return dst
}

// ApplyRisographHalftone renders an image through a 2-color physical screen print model.
// Plate 1: Terracotta midtone ink screened at 15 degrees.
// Plate 2: Espresso shadow ink screened at 45 degrees.
// Inks are blended multiplicatively over warm cotton paper.
func ApplyRisographHalftone(src image.Image) *image.RGBA {
	bounds := src.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	out := image.NewRGBA(image.Rect(0, 0, w, h))

	paperR := float64(PaperBase.R) / 255.0
	paperG := float64(PaperBase.G) / 255.0
	paperB := float64(PaperBase.B) / 255.0

	espressoR := float64(EspressoInk.R) / 255.0
	espressoG := float64(EspressoInk.G) / 255.0
	espressoB := float64(EspressoInk.B) / 255.0

	terracottaR := float64(TerracottaInk.R) / 255.0
	terracottaG := float64(TerracottaInk.G) / 255.0
	terracottaB := float64(TerracottaInk.B) / 255.0

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, _ := src.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()

			// 1. Calculate Photometric Luminance (Rec. 601)
			rf := float64(r) / 65535.0
			gf := float64(g) / 65535.0
			bf := float64(b) / 65535.0
			lum := 0.299*rf + 0.587*gf + 0.114*bf

			// Overall ink density (0.0 = white/light, 1.0 = deep shadow)
			density := 1.0 - lum

			// 2. Separate Plate Densities
			// Espresso plate captures deep shadows (density > 0.35)
			shadowDensity := 0.0
			if density > 0.35 {
				shadowDensity = math.Min(1.0, (density-0.35)/0.65)
				shadowDensity = math.Pow(shadowDensity, 1.15)
			}

			// Terracotta plate captures midtone richness and warm color hues
			warmth := math.Max(0.0, rf-bf) * 0.35
			midtoneDensity := 0.0
			if density > 0.08 {
				midtoneDensity = math.Min(1.0, (density-0.08)/0.72+warmth)
			}

			// 3. Compute Rotated 2D Halftone Screen Dot Thresholds
			dotShadow := HalftoneThreshold(x, y, AngleEspresso, DotPeriodPixels)
			printShadow := shadowDensity > 0.0 && shadowDensity >= (1.0-dotShadow)

			dotMidtone := HalftoneThreshold(x, y, AngleTerracotta, DotPeriodPixels)
			printMidtone := midtoneDensity > 0.0 && midtoneDensity >= (1.0-dotMidtone)

			// 4. Subtractive Multiplicative Ink Deposition on Paper Base
			pixR := paperR
			pixG := paperG
			pixB := paperB

			if printMidtone {
				pixR *= terracottaR
				pixG *= terracottaG
				pixB *= terracottaB
			}

			if printShadow {
				pixR *= espressoR
				pixG *= espressoG
				pixB *= espressoB
			}

			out.SetRGBA(x, y, color.RGBA{
				R: uint8(math.Round(pixR * 255.0)),
				G: uint8(math.Round(pixG * 255.0)),
				B: uint8(math.Round(pixB * 255.0)),
				A: 255,
			})
		}
	}

	return out
}

// HalftoneThreshold evaluates the continuous 2D rotated cosine dot profile at (x, y).
// It returns a value in [0.0, 1.0], where 1.0 is the dot center and 0.0 is the cell corner.
func HalftoneThreshold(x, y int, angleRad, period float64) float64 {
	fx := float64(x)
	fy := float64(y)

	// Rotational coordinate mapping
	cosA := math.Cos(angleRad)
	sinA := math.Sin(angleRad)

	u := fx*cosA - fy*sinA
	v := fx*sinA + fy*cosA

	// 2D Cosine Euclidean dot pattern
	cosU := math.Cos(2.0 * math.Pi * u / period)
	cosV := math.Cos(2.0 * math.Pi * v / period)

	// Normalized to [0.0, 1.0]
	return 0.5 + 0.25*(cosU+cosV)
}

// EnsureSpecimens generates 3 cohesive vintage specimens into srcImagesDir/specimens
// if the specimens folder is not yet populated.
func EnsureSpecimens(imagesDir string) error {
	specimensDir := filepath.Join(imagesDir, "specimens")
	testFile := filepath.Join(specimensDir, "armillary.riso.png")

	if _, err := os.Stat(testFile); err == nil {
		return nil // Specimens already exist
	}

	if err := os.MkdirAll(specimensDir, 0755); err != nil {
		return err
	}

	// 1. Armillary Sphere Specimen
	if err := createArmillarySpecimen(filepath.Join(specimensDir, "armillary.riso.png")); err != nil {
		return err
	}

	// 2. Monograph Grid Specimen
	if err := createMonographSpecimen(filepath.Join(specimensDir, "monograph.riso.png")); err != nil {
		return err
	}

	// 3. Contour Elevation Specimen
	if err := createElevationSpecimen(filepath.Join(specimensDir, "elevation.riso.png")); err != nil {
		return err
	}

	return nil
}

// createArmillarySpecimen draws concentric orbits, axes, and coordinate ticks.
func createArmillarySpecimen(dstPath string) error {
	w, h := 600, 450
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 240, G: 235, B: 225, A: 255})
		}
	}

	cx, cy := float64(w)/2.0, float64(h)/2.0

	// Draw concentric circles with varying intensities
	radii := []float64{40, 80, 120, 160, 190}
	for i, r := range radii {
		shade := uint8(40 + i*30)
		for a := 0.0; a < 2.0*math.Pi; a += 0.005 {
			px := int(cx + r*math.Cos(a))
			py := int(cy + r*math.Sin(a))
			if px >= 0 && px < w && py >= 0 && py < h {
				img.SetRGBA(px, py, color.RGBA{R: shade, G: shade, B: shade, A: 255})
			}
		}
	}

	// Draw inclined elliptical celestial equator
	for a := 0.0; a < 2.0*math.Pi; a += 0.005 {
		px := int(cx + 175.0*math.Cos(a))
		py := int(cy + 65.0*math.Sin(a))
		if px >= 0 && px < w && py >= 0 && py < h {
			img.SetRGBA(px, py, color.RGBA{R: 200, G: 70, B: 40, A: 255})
		}
	}

	// Draw polar axis and crosshair lines
	for y := 20; y < h-20; y++ {
		img.SetRGBA(int(cx), y, color.RGBA{R: 30, G: 30, B: 30, A: 255})
	}
	for x := 20; x < w-20; x++ {
		img.SetRGBA(x, int(cy), color.RGBA{R: 60, G: 60, B: 60, A: 255})
	}

	f, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// createMonographSpecimen creates a Swiss typographic layout and calibration wedges.
func createMonographSpecimen(dstPath string) error {
	w, h := 600, 450
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			val := uint8(230 + (x*20)/w)
			img.SetRGBA(x, y, color.RGBA{R: val, G: val, B: val - 10, A: 255})
		}
	}

	for y := 60; y < h-60; y += 40 {
		for x := 60; x < w-60; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 120, G: 120, B: 120, A: 255})
		}
	}

	for i := 0; i < 6; i++ {
		xStart := 80 + i*75
		tone := uint8(20 + i*40)
		for dy := 0; dy < 35; dy++ {
			for dx := 0; dx < 50; dx++ {
				img.SetRGBA(xStart+dx, 320+dy, color.RGBA{R: tone, G: tone / 2, B: 30, A: 255})
			}
		}
	}

	f, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// createElevationSpecimen creates isometric waveform contours.
func createElevationSpecimen(dstPath string) error {
	w, h := 600, 450
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 245, G: 240, B: 232, A: 255})
		}
	}

	for i := 0; i < 24; i++ {
		baseY := 80 + i*14
		for x := 40; x < w-40; x++ {
			fx := float64(x)
			dist := (fx - float64(w)/2.0) / 75.0
			elevation := 55.0 * math.Exp(-dist*dist*0.5) * math.Sin(float64(i)*0.4+fx*0.02)
			py := int(float64(baseY) - elevation)
			if py >= 0 && py < h {
				colorTone := uint8(30 + i*8)
				img.SetRGBA(x, py, color.RGBA{R: colorTone, G: colorTone + 10, B: colorTone, A: 255})
			}
		}
	}

	f, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
