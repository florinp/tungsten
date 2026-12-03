package entry

import (
	"github.com/florinp/tungsten/internal/format"
	"github.com/florinp/tungsten/internal/upload"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// ImageEntry shows one image, or a list of them.
type ImageEntry struct {
	EntryBase[*ImageEntry]
	disk     *string
	circular bool
	stacked  bool
	size     int
	limit    int
	alt      func(c schema.Context, value any) string
}

// Image returns an entry showing the image at the value of name: a URL,
// or with Disk, a path on a storage disk. A list of them shows them all.
func Image(name string) *ImageEntry {
	e := &ImageEntry{size: 160}
	e.EntryBase = newEntryBase(e, name)

	return e
}

// Disk reads the values as paths on the storage disk named name, such as
// "public", or the app's default disk for "". A private disk's images get
// temporary URLs.
func (e *ImageEntry) Disk(name string) *ImageEntry {
	e.disk = &name

	return e
}

// Circular crops the images to circles, as avatars.
func (e *ImageEntry) Circular() *ImageEntry {
	e.circular = true

	return e
}

// Stacked overlaps the images, as a row of avatars.
func (e *ImageEntry) Stacked() *ImageEntry {
	e.stacked = true

	return e
}

// Height sets the images' height in pixels; the default is 160.
func (e *ImageEntry) Height(px int) *ImageEntry {
	e.size = px

	return e
}

// Limit shows at most n images, with a count of the others.
func (e *ImageEntry) Limit(n int) *ImageEntry {
	e.limit = n

	return e
}

// AltUsing sets each image's text alternative.
func (e *ImageEntry) AltUsing(fn func(c schema.Context, value any) string) *ImageEntry {
	e.alt = fn

	return e
}

// Node renders the entry.
func (e *ImageEntry) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	raw, err := e.state(c)
	if err != nil {
		return wire.Node{}, err
	}
	values, ok := raw.([]any)
	if !ok {
		values = []any{raw}
	}
	props := wire.ImageEntryProps{EntryProps: e.props(), Images: []wire.EntryImage{}, Circular: e.circular, Stacked: e.stacked, Size: e.size}
	for _, v := range values {
		src := format.Text(c, v)
		if src == "" {
			continue
		}
		if e.limit > 0 && len(props.Images) == e.limit {
			props.More++
			continue
		}
		if e.disk != nil {
			src = upload.URL(c, upload.DiskNamed(c, *e.disk), src)
		}
		image := wire.EntryImage{Src: src}
		if e.alt != nil {
			image.Alt = e.alt(c, v)
		}
		props.Images = append(props.Images, image)
	}

	return e.node(at, "entry.image", props), nil
}
