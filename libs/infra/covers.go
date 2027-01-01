package infra

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"time"

	"github.com/mxshdev/minipick/libs/domain"
)

type Covers struct {
	Root   *os.Root
	Client *http.Client
	Base   string
	next   time.Time
}

func (c *Covers) Fetch(g domain.Game) error {
	time.Sleep(time.Until(c.next))
	c.next = time.Now().Add(time.Second)
	endpoint := c.Base + "/" + url.PathEscape(g.Provider) + "/Named_Boxarts/" + url.PathEscape(g.Remote())
	resp, err := c.Client.Get(endpoint)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == 404 {
		return fs.ErrNotExist
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > 6<<20 {
		return errors.New("cover too large")
	}
	img, err := thumbnail(io.LimitReader(resp.Body, 6<<20))
	if err != nil {
		return err
	}
	dst := g.Cover()
	if err = c.Root.MkdirAll(path.Dir(dst), 0755); err != nil {
		return err
	}
	tmp := dst + ".part"
	file, err := c.Root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer func() { _ = c.Root.Remove(tmp) }()
	err = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(file, img)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	if _, err = c.Root.Lstat(dst); !errors.Is(err, fs.ErrNotExist) {
		return fs.ErrExist
	}
	return c.Root.Rename(tmp, dst)
}

func thumbnail(src io.Reader) (image.Image, error) {
	r := bufio.NewReader(src)
	header, err := r.Peek(33)
	if err != nil {
		return nil, err
	}
	if string(header[:8]) != "\x89PNG\r\n\x1a\n" || string(header[12:16]) != "IHDR" {
		return nil, errors.New("invalid PNG")
	}
	w, h := int(binary.BigEndian.Uint32(header[16:20])), int(binary.BigEndian.Uint32(header[20:24]))
	if w <= 0 || h <= 0 || w > 4096 || h > 4096 || w*h > 4000000 {
		return nil, errors.New("invalid cover size")
	}
	img, err := png.Decode(r)
	if err != nil {
		return nil, err
	}
	if w <= 250 && h <= 360 {
		return img, nil
	}
	width, height := min(250, max(1, w*360/h)), min(360, max(1, h*250/w))
	out := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			out.Set(x, y, img.At(x*w/width, y*h/height))
		}
	}
	return out, nil
}
