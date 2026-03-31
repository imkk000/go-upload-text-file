package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const (
	uploadPath   = "uploads"
	textFilename = "content_%d.txt"
)

func main() {
	var addr string
	flag.StringVar(&addr, "addr", ":9999", "set port")
	flag.Parse()

	e := echo.New()

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.Static("/", "public")
	e.Any("/upload", upload)

	sc := echo.StartConfig{Address: addr}
	if err := sc.Start(context.Background(), e); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}

func upload(c *echo.Context) error {
	switch c.FormValue("type") {
	case "text":
		text := c.FormValue("text")
		if len(text) == 0 {
			return echo.NewHTTPError(http.StatusBadRequest, "empty content")
		}
		filename := fmt.Sprintf(textFilename, time.Now().Unix())
		filename = filepath.Join(uploadPath, filename)
		if err := os.WriteFile(filename, []byte(text), 0o644); err != nil {
			return err
		}
	case "file":
		file, err := c.FormFile("file")
		if err != nil {
			return err
		}
		src, err := file.Open()
		if err != nil {
			return err
		}
		defer src.Close()

		filename := filepath.Join(uploadPath, file.Filename)
		dst, err := os.Create(filename)
		if err != nil {
			return err
		}
		defer dst.Close()

		if _, err = io.Copy(dst, src); err != nil {
			return err
		}
	default:
		return echo.NewHTTPError(http.StatusBadRequest, "invalid type")
	}

	return c.Redirect(http.StatusMovedPermanently, "/")
}
