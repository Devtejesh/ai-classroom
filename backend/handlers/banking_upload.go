package handlers

import (
	"ai-classroom/backend/banking"
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

func privatePapers(c *gin.Context, db *sql.DB) ([]banking.Paper, error) {
	rows, e := db.QueryContext(c.Request.Context(), `SELECT paper FROM banking_private_papers WHERE user_id=$1 ORDER BY created_at DESC LIMIT 100`, c.GetInt64("user_id"))
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []banking.Paper{}
	for rows.Next() {
		var b []byte
		var p banking.Paper
		if e = rows.Scan(&b); e != nil {
			return nil, e
		}
		if e = json.Unmarshal(b, &p); e != nil {
			return nil, e
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

var bankingParseSlots = make(chan struct{}, 2)

func registerBankingUploads(g *gin.RouterGroup, db *sql.DB) {
	g.POST("/uploads/parse", func(c *gin.Context) {
		select {
		case bankingParseSlots <- struct{}{}:
			defer func() { <-bankingParseSlots }()
		default:
			c.JSON(429, gin.H{"error": "Two papers are already processing; try again shortly"})
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 11<<20)
		f, h, e := c.Request.FormFile("paper")
		if e != nil {
			c.JSON(400, gin.H{"error": "Choose a PDF, DOCX or TXT under 10 MB"})
			return
		}
		defer f.Close()
		if c.Request.MultipartForm != nil {
			defer c.Request.MultipartForm.RemoveAll()
		}
		b, e := io.ReadAll(io.LimitReader(f, 10<<20+1))
		if e != nil || len(b) > 10<<20 {
			c.JSON(400, gin.H{"error": "File too large"})
			return
		}
		var text string
		var pdfPath string
		var images map[string][]string
		warnings := []string{}
		switch {
		case bytes.HasPrefix(b, []byte("%PDF-")):
			tmp, e := os.CreateTemp("", "banking-*.pdf")
			if e != nil {
				c.JSON(503, gin.H{"error": "Temporary storage unavailable"})
				return
			}
			defer os.Remove(tmp.Name())
			pdfPath = tmp.Name()
			_, e = tmp.Write(b)
			tmp.Close()
			if e != nil {
				c.JSON(503, gin.H{"error": "Write failed"})
				return
			}
			ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
			defer cancel()
			pageCount, countErr := banking.PDFPageCount(ctx, tmp.Name())
			if countErr != nil || pageCount > 100 {
				c.JSON(422, gin.H{"error": "PDF must be readable and at most 100 pages"})
				return
			}
			cmd := exec.CommandContext(ctx, "pdftotext", "-f", "1", "-l", "100", "-layout", tmp.Name(), "-")
			stdout, e := cmd.StdoutPipe()
			if e != nil || cmd.Start() != nil {
				c.JSON(422, gin.H{"error": "PDF parser unavailable"})
				return
			}
			out, e := io.ReadAll(io.LimitReader(stdout, 512<<10+1))
			if len(out) > 512<<10 {
				cancel()
			}
			wait := cmd.Wait()
			if e != nil || wait != nil || len(out) > 512<<10 {
				c.JSON(422, gin.H{"error": "PDF extraction failed or exceeded limit"})
				return
			}
			text = string(out)
		case strings.HasSuffix(strings.ToLower(h.Filename), ".docx"):
			z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
			if e != nil {
				c.JSON(422, gin.H{"error": "Invalid DOCX"})
				return
			}
			for _, entry := range z.File {
				if entry.Name != "word/document.xml" {
					continue
				}
				r, e := entry.Open()
				if e != nil {
					break
				}
				raw, e := io.ReadAll(io.LimitReader(r, 2<<20+1))
				r.Close()
				if e != nil || len(raw) > 2<<20 {
					break
				}
				dec := xml.NewDecoder(bytes.NewReader(raw))
				var s strings.Builder
				inText := false
				for {
					tok, e := dec.Token()
					if e != nil {
						break
					}
					switch t := tok.(type) {
					case xml.StartElement:
						if t.Name.Local == "t" {
							inText = true
						}
					case xml.EndElement:
						if t.Name.Local == "t" {
							inText = false
						}
						if t.Name.Local == "p" {
							s.WriteByte('\n')
						}
					case xml.CharData:
						if inText {
							s.Write([]byte(t))
						}
					}
				}
				text = s.String()
				break
			}
		case strings.HasSuffix(strings.ToLower(h.Filename), ".txt"):
			text = string(b)
		default:
			c.JSON(415, gin.H{"error": "Supported formats: text PDF, DOCX, TXT. Scans require manual transcription in this release."})
			return
		}
		if len(text) > 512<<10 {
			c.JSON(422, gin.H{"error": "Extracted text too large"})
			return
		}
		qs := banking.ParseDraft(text)
		if len(qs) > 300 {
			c.JSON(422, gin.H{"error": "Split into papers of at most 300 questions"})
			return
		}
		expected, minutes := banking.DraftMetadata(text)
		if pdfPath != "" && len(qs) > 0 {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
			defer cancel()
			var layoutWarnings []string
			images, layoutWarnings, e = banking.PDFVisuals(ctx, pdfPath, qs)
			if e != nil {
				warnings = append(warnings, "PDF layout inspection unavailable; check visual questions before saving.")
			} else {
				warnings = append(warnings, layoutWarnings...)
			}
		}
		if expected > 0 && expected != len(qs) {
			warnings = append(warnings, fmt.Sprintf("Source declares %d questions; extracted %d. Review missing questions.", expected, len(qs)))
		}
		if len(qs) == 0 {
			c.JSON(422, gin.H{"error": "No text questions recognized. Scanned PDFs need a text layer or manual transcription."})
			return
		}
		detectedExam, detectedStage := banking.DetectExam(text)
		matched := 0
		for _, q := range qs {
			if q.Correct >= 0 {
				matched++
			}
		}

		if len(qs) > 300 {
			c.JSON(422, gin.H{"error": "Split into papers of at most 300 questions"})
			return
		}
		c.JSON(200, gin.H{"questions": qs, "images": images, "warnings": warnings, "expected_count": expected, "duration_minutes": minutes, "matched_keys": matched, "exam": detectedExam, "stage": detectedStage, "title": h.Filename})
	})
	g.POST("/uploads", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 7<<20)
		var req struct {
			Paper     banking.Paper `json:"paper"`
			Confirmed bool          `json:"confirmed"`
		}
		if c.ShouldBindJSON(&req) != nil || !req.Confirmed {
			c.JSON(400, gin.H{"error": "Confirm permission to use this paper first"})
			return
		}
		p := req.Paper
		p.ID = "pending"
		p.Kind = "private_upload"
		p.OrganizerID = 0
		p.CloseAt = nil
		if len(p.Title) > 240 {
			c.JSON(400, gin.H{"error": "Title too long"})
			return
		}
		p.Source = "Private user upload — source keys, not independently verified"
		p.Rights = "Private use confirmed"
		p.Reviewer = "Uploader"
		p.Year = 0
		p.Shift = ""
		if e := banking.ValidatePrivate(p); e != nil {
			c.JSON(400, gin.H{"error": e.Error()})
			return
		}
		raw, _ := json.Marshal(p)
		p.ID = fmt.Sprintf("private-%x", sha256.Sum256(raw))
		raw, _ = json.Marshal(p)
		tx, e := db.BeginTx(c.Request.Context(), nil)
		if e != nil {
			c.JSON(503, gin.H{"error": "Storage unavailable"})
			return
		}
		defer tx.Rollback()
		user := c.GetInt64("user_id")
		if _, e = tx.ExecContext(c.Request.Context(), "SELECT pg_advisory_xact_lock(hashtext('banking-private'),hashtext($1))", fmt.Sprint(user)); e != nil {
			c.JSON(503, gin.H{"error": "Storage unavailable"})
			return
		}
		var count int
		if e = tx.QueryRowContext(c.Request.Context(), "SELECT count(*) FROM banking_private_papers WHERE user_id=$1", user).Scan(&count); e != nil || count >= 100 {
			c.JSON(409, gin.H{"error": "Private library limit (100) or storage unavailable"})
			return
		}
		if _, e = tx.ExecContext(c.Request.Context(), "INSERT INTO banking_private_papers(user_id,paper_id,paper) VALUES($1,$2,$3::jsonb) ON CONFLICT DO NOTHING", user, p.ID, string(raw)); e != nil || tx.Commit() != nil {
			c.JSON(503, gin.H{"error": "Save failed"})
			return
		}
		c.JSON(201, gin.H{"id": p.ID})
	})
	g.DELETE("/uploads/:paperID", func(c *gin.Context) {
		_, e := db.ExecContext(c.Request.Context(), "DELETE FROM banking_private_papers WHERE user_id=$1 AND paper_id=$2", c.GetInt64("user_id"), c.Param("paperID"))
		if e != nil {
			c.JSON(503, gin.H{"error": "Delete failed"})
			return
		}
		c.Status(204)
	})
}
