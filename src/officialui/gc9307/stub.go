package gc9307

import "image"

type Device interface {
	FillRectangleWithImage(x, y, width, height int16, img *image.RGBA) error
}
