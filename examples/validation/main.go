package main

import (
	"fmt"

	"github.com/eastcitysoftware/danom/check"
)

type Transform struct {
	Mode           string
	OutputMimeType string
	Quality        string
	Dimensions
	Crop
}

type Dimensions struct {
	Width  int
	Height int
}

type Crop struct {
	CropX string
	CropY string
}

func newDimensionsValidator() check.Validator[Dimensions] {
	return check.NewValidator(
		check.NewRule(
			"AtLeastOne",
			func(value Dimensions) Dimensions { return value },
			check.NewFact(
				func(value Dimensions) bool {
					return value.Width > 0 || value.Height > 0
				},
				check.NewMessage("'%s' requires a positive width or height"),
			),
		),
	)
}

func newCropValidator() check.Validator[Crop] {
	return check.NewValidator(
		check.NewRule(
			"CropX",
			func(value Crop) string { return value.CropX },
			check.StrAnyOf("left", "right", "center"),
		),
		check.NewRule(
			"CropY",
			func(value Crop) string { return value.CropY },
			check.StrAnyOf("top", "bottom", "center"),
		),
	)
}

func newTransformValidator() check.Validator[Transform] {
	return check.NewValidator(
		check.NewRule(
			"Mode",
			func(value Transform) string { return value.Mode },
			check.StrAnyOf("scale", "crop"),
		),
		check.NewRule(
			"OutputMimeType",
			func(value Transform) string { return value.OutputMimeType },
			check.StrAnyOf("image/jpeg", "image/png", "image/webp"),
		),
		check.NewRule(
			"Quality",
			func(value Transform) string { return value.Quality },
			check.StrAnyOf("full", "high", "medium", "low"),
		),
		check.ValidateUsing(
			"Dimensions",
			func(value Transform) Dimensions { return value.Dimensions },
			newDimensionsValidator(),
		),
		check.ValidateUsing(
			"Crop",
			func(value Transform) Crop { return value.Crop },
			newCropValidator(),
		),
	)
}

func main() {
	request := Transform{
		Mode:           "resize",
		OutputMimeType: "image/tiff",
		Quality:        "draft",
		Dimensions:     Dimensions{},
		Crop:           Crop{CropX: "middle", CropY: "center"},
	}

	if errors, ok := newTransformValidator().Validate(request).ErrorValue(); ok {
		fmt.Println("invalid transform request:")
		fmt.Println(errors)
		return
	}

	fmt.Println("transform request is valid")
}
