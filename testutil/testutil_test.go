package testutil

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompareWithGoldenAcrossColorModels(t *testing.T) {
	// Rendered frames are *image.RGBA with transparent pixels. PNG stores
	// them as NRGBA, so the decoded golden file uses a different color model
	// than the image itself even though every pixel matches.
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 0, color.RGBA{R: 64, G: 32, B: 16, A: 255})

	golden := filepath.Join(t.TempDir(), "golden.png")
	f, err := os.Create(golden)
	require.NoError(t, err)
	require.NoError(t, png.Encode(f, img))
	require.NoError(t, f.Close())

	CompareWithGolden(t, img, golden)
}

func TestFormatTestNameIsStable(t *testing.T) {
	params := map[string]interface{}{"b": 2, "a": 1, "c": "x"}
	for i := 0; i < 20; i++ {
		assert.Equal(t, "case_a=1_b=2_c=x", FormatTestName("case", params))
	}
	assert.Equal(t, "case", FormatTestName("case", nil))
}
