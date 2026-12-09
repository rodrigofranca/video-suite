package app

import (
	"context"
	"errors"
	"hash"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"time"
	jobcontracts "ultramedia/job-contracts"
	"unicode/utf8"
)

// What uploads have in common: names, the MP4 check and a reader that
// counts, hashes and stops at a limit.

// maxName is the longest preset or library file name, in characters.
const maxName = 60

// cleanName trims a name and checks its length.
func cleanName(name string) (string, bool) {
	name = strings.Join(strings.Fields(name), " ")
	return name, name != "" && utf8.RuneCountInString(name) <= maxName
}

// CleanFilename keeps only the base name, for display. It is never used to
// build a storage key.
func CleanFilename(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, `\`, "/"))
	if name == "." || name == "/" {
		name = "upload.mp4"
	}
	if len(name) > 255 {
		name = name[len(name)-255:]
	}
	return name
}

// uploadFormat is a kind of file the upload accepts.
type uploadFormat struct {
	kind  string // the asset kind it makes
	mime  string
	what  string // for the error when its content does not match
	sniff func(head []byte) bool
}

// uploadFormats are the files the upload accepts, by extension: MP4 videos,
// and sound files for podcasts (docs/adr/0045).
var uploadFormats = map[string]uploadFormat{
	".mp4": {jobcontracts.KindVideo, "video/mp4", "an MP4 video", isMP4},
	".m4a": {jobcontracts.KindAudio, "audio/mp4", "an M4A sound file", isMP4},
	".mp3": {jobcontracts.KindAudio, "audio/mpeg", "an MP3 sound file", isMP3},
	".wav": {jobcontracts.KindAudio, "audio/wav", "a WAV sound file", isWAV},
}

// isMP3 checks for an ID3 tag or an MPEG audio frame header.
func isMP3(head []byte) bool {
	return len(head) >= 3 && (string(head[:3]) == "ID3" || head[0] == 0xFF && head[1]&0xE0 == 0xE0)
}

// isWAV checks for the RIFF header of a WAVE file.
func isWAV(head []byte) bool {
	return len(head) >= 12 && string(head[:4]) == "RIFF" && string(head[8:12]) == "WAVE"
}

// isMP4 checks for the "ftyp" box that starts every MP4 (ISO BMFF) file.
func isMP4(head []byte) bool {
	return len(head) >= 8 && string(head[4:8]) == "ftyp"
}

var errTooLarge = errors.New("file too large")

// countingReader hashes (when hash is set) and counts what passes through
// it, stops after limit bytes and remembers the first read error, to tell
// "too large" apart from storage errors.
type countingReader struct {
	r     io.Reader
	hash  hash.Hash
	n     int64
	limit int64
	err   error
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	if c.hash != nil {
		c.hash.Write(p[:n])
	}
	if c.n > c.limit {
		c.err = errTooLarge
		return n, errTooLarge
	}
	if err != nil && err != io.EOF && c.err == nil {
		c.err = err
	}
	return n, err
}

// removeFile deletes a stored file even if the caller went away; a failure
// only leaves an orphan file, so it is logged.
func removeFile(ctx context.Context, files Files, log *slog.Logger, key string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := files.Delete(ctx, key); err != nil {
		log.Warn("could not delete a stored file", "key", key, "error", err)
	}
}

func orDiscard(log *slog.Logger) *slog.Logger {
	if log == nil {
		return slog.New(slog.DiscardHandler)
	}
	return log
}
