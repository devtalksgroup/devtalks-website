package storage

import (
	"errors"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

var validName = regexp.MustCompile("^[a-f0-9]{64}\\.jpg$")

type Images struct{ Dir string }

func (s Images) Save(src io.ReadSeeker) (string, error) {
	cfg, format, err := image.DecodeConfig(src)
	if err != nil || (format != "jpeg" && format != "png") || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 || int64(cfg.Width)*int64(cfg.Height) > 12000000 {
		return "", errors.New("invalid image format or dimensions")
	}
	if _, err = src.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	im, _, err := image.Decode(src)
	if err != nil {
		return "", err
	}
	name, err := web.Token()
	if err != nil {
		return "", err
	}
	name += ".jpg"
	if err = os.MkdirAll(s.Dir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(s.Dir, name)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	if err = jpeg.Encode(f, im, &jpeg.Options{Quality: 85}); err != nil {
		f.Close()
		os.Remove(path)
		return "", err
	}
	if err = f.Close(); err != nil {
		os.Remove(path)
		return "", err
	}
	return name, nil
}
func (s Images) Path(name string) (string, error) {
	if !validName.MatchString(name) {
		return "", errors.New("invalid image name")
	}
	return filepath.Join(s.Dir, name), nil
}
func (s Images) Remove(name string) error {
	p, err := s.Path(name)
	if err != nil {
		return err
	}
	return os.Remove(p)
}
