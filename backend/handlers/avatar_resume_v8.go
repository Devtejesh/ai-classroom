package handlers

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const resumeLimitV8 = 4 << 20

// Extract in memory; never save the uploaded resume to the database or filesystem.
func (h *AvatarHandler) ExtractResumeV8(c *gin.Context) {
	if _, ok := avatarUser(c); !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, resumeLimitV8+65536)
	file, header, err := c.Request.FormFile("resume")
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}
	if err != nil {
		c.JSON(400, gin.H{"error": "Upload a PDF, DOCX or TXT resume up to 4 MB"})
		return
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, resumeLimitV8+1))
	if err != nil || len(raw) > resumeLimitV8 {
		c.JSON(400, gin.H{"error": "Resume is too large or unreadable"})
		return
	}
	var text string
	switch strings.ToLower(filepath.Ext(header.Filename)) {
	case ".txt":
		if utf8.Valid(raw) {
			text = string(raw)
		}
	case ".pdf":
		if !bytes.HasPrefix(raw, []byte("%PDF-")) {
			break
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "pdftotext", "-f", "1", "-l", "8", "-layout", "-", "-")
		cmd.Stdin = bytes.NewReader(raw)
		out := &resumeOutputV8{}
		cmd.Stdout = out
		if cmd.Run() == nil {
			text = out.String()
		}
	case ".docx":
		z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
		if e != nil {
			break
		}
		for _, f := range z.File {
			if f.Name != "word/document.xml" || f.UncompressedSize64 > 2<<20 {
				continue
			}
			r, e := f.Open()
			if e != nil {
				break
			}
			d := xml.NewDecoder(io.LimitReader(r, 2<<20))
			var b strings.Builder
			ok := true
			for {
				tok, e := d.Token()
				if e == io.EOF {
					break
				}
				if e != nil {
					ok = false
					break
				}
				switch t := tok.(type) {
				case xml.StartElement:
					if t.Name.Local == "t" {
						var v string
						if d.DecodeElement(&v, &t) != nil {
							ok = false
							break
						}
						b.WriteString(v)
					}
				case xml.EndElement:
					if t.Name.Local == "p" {
						b.WriteByte('\n')
					}
				}
				if b.Len() > 128<<10 {
					ok = false
					break
				}
			}
			r.Close()
			if ok {
				text = b.String()
			}
			break
		}
	}
	text = strings.TrimSpace(text)
	if text == "" {
		c.JSON(422, gin.H{"error": "No readable resume text. Use a text-based PDF/DOCX or paste resume text."})
		return
	}
	runes := []rune(text)
	if len(runes) > 6000 {
		text = string(runes[:6000])
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, gin.H{"text": text})
}

type resumeOutputV8 struct{ bytes.Buffer }

func (b *resumeOutputV8) Write(p []byte) (int, error) {
	if b.Len()+len(p) > 128<<10 {
		return 0, io.ErrShortBuffer
	}
	return b.Buffer.Write(p)
}
