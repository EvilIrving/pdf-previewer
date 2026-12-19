package pdfdoc

import "math"

// FitMode controls how a PDF page fits inside the viewport before applying the user zoom multiplier.
type FitMode string

const (
	FitPage  FitMode = "page"
	FitWidth FitMode = "width"
)

const (
	MinZoom       = 0.5
	MaxZoom       = 2.0
	ZoomStep      = 0.1
	DefaultZoom   = 1.0
	LongPageRatio = 0.5

	minRenderDPI = 36
	maxRenderDPI = 400
	uiMinDPI     = 72
	uiMaxDPI     = 288
)

// PageSize holds a PDF page's dimensions in points (1/72 inch).
type PageSize struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// ClampZoom constrains zoom to [MinZoom, MaxZoom] and rounds to 2 decimal places
// to eliminate floating-point drift across repeated step adjustments.
func ClampZoom(z float64) float64 {
	if math.IsNaN(z) || math.IsInf(z, 0) || z <= 0 {
		return DefaultZoom
	}
	if z < MinZoom {
		z = MinZoom
	}
	if z > MaxZoom {
		z = MaxZoom
	}
	return math.Round(z*100) / 100
}

// DetectFitMode selects FitWidth for single-page tall documents (long infographics,
// continuous exports) and FitPage for standard documents.
func DetectFitMode(pageCount int, firstPage PageSize) FitMode {
	if pageCount == 1 && firstPage.Height > 0 && firstPage.Width > 0 {
		if (firstPage.Width / firstPage.Height) < LongPageRatio {
			return FitWidth
		}
	}
	return FitPage
}

// ComputeRenderLayout calculates display dimensions in logical points and target rasterization DPI
// for a page inside a viewport of (viewportW, viewportH) points.
func ComputeRenderLayout(page PageSize, viewportW, viewportH float64, mode FitMode, zoom float64, dpr float64) (displayW, displayH float64, dpi int) {
	if page.Width <= 0 {
		page.Width = 595
	}
	if page.Height <= 0 {
		page.Height = 842
	}
	if viewportW <= 64 {
		viewportW = 900
	}
	if viewportH <= 64 {
		viewportH = 700
	}
	if dpr <= 0 {
		dpr = 1
	}

	const padding = 32.0
	availW := math.Max(120, viewportW-padding)
	availH := math.Max(120, viewportH-padding)

	var baseScale float64
	if mode == FitWidth {
		baseScale = (availW / page.Width) * 0.92
	} else {
		scaleW := availW / page.Width
		scaleH := availH / page.Height
		baseScale = math.Min(scaleW, scaleH)
	}
	if baseScale <= 0 {
		baseScale = 1
	}

	scale := baseScale * ClampZoom(zoom)
	displayW = math.Max(64, math.Round(page.Width*scale))
	displayH = math.Max(64, math.Round(page.Height*scale))

	targetDPI := int(math.Round(72.0 * scale * dpr))
	// Snap DPI to multiples of 12 to improve cache hit rates across minor window resizes.
	targetDPI = ((targetDPI + 6) / 12) * 12
	if targetDPI < uiMinDPI {
		targetDPI = uiMinDPI
	}
	if targetDPI > uiMaxDPI {
		targetDPI = uiMaxDPI
	}
	return displayW, displayH, targetDPI
}
