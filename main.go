package main

import (
	"cmp"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strings"

	_ "github.com/joho/godotenv/autoload"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
)

var (
	host     = cmp.Or(os.Getenv(`HOST`), `localhost`)
	port     = cmp.Or(os.Getenv(`PORT`), `8080`)
	secret   = []byte(os.Getenv(`SECRET`))
	command  = os.Getenv(`COMMAND`)
	logLevel = os.Getenv(`LOG_LEVEL`)
)

func main() {
	if len(secret) == 0 || len(command) == 0 {
		slog.Error(`secret or script are missing`)
	}

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	if logLevel == `DEBUG` {
		e.Logger.SetLevel(log.DEBUG)
	}

	e.POST(`/hook`, func(c echo.Context) error {
		payload, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return err
		}

		header := c.Request().Header.Get(`X-Hub-Signature-256`)
		hexSignature := strings.TrimPrefix(header, `sha256=`)
		signature, err := hex.AppendDecode([]byte{}, []byte(hexSignature))
		if err != nil {
			return err
		}

		err = verify(secret, payload, signature)
		if err != nil {
			return err
		}

		output, err := exec.Command(command).Output()
		if err != nil {
			return err
		}

		c.Logger().Debugj(map[string]any{
			`message`: `command returned successfully`,
			`stdout`:  strings.ToValidUTF8(string(output), `?`),
		})

		return c.JSON(http.StatusOK, map[string]any{`message`: `ok`})
	})

	err := e.Start(fmt.Sprintf(`%s:%s`, host, port))
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error(`failed to start server`, `error`, err)
	}
}
