package app

import (
	"context"
	"errors"
	"strings"
)

// A news article read from its address (docs/adr/0047): POST /texts with
// {"url": ...} instead of the text. The page reader is an adapter
// (internal/page); the use case only sees what it found.

// Page is what a page reader found on an article's page.
type Page struct {
	URL         string // the address read, after redirects
	Title       string
	Author      string
	Section     string // the site's section, used as the category
	Description string
	ImageURL    string
	// Text is the article: paragraphs separated by blank lines, its
	// subheadings as "## " lines.
	Text string
}

// PageReader reads an article from its address.
type PageReader interface {
	Read(ctx context.Context, address string) (Page, error)
}

// Errors a page reader returns for a page it will not or cannot read; any
// other error means the site could not be reached.
var (
	// ErrPageNotAllowed: the address is not on a site the reader accepts
	// (PAGE_HOSTS), or not a web address at all.
	ErrPageNotAllowed = errors.New("page not allowed")
	// ErrPageNoArticle: the page was read, but holds no article text (or
	// only a little of it: a page for subscribers, a gallery, a video).
	ErrPageNoArticle = errors.New("no article on the page")
)

// pageError turns a page reader's error into the use case's answer.
func pageError(err error) error {
	switch {
	case errors.Is(err, ErrPageNotAllowed):
		return &Error{Kind: Invalid, Msg: "url: " + strings.TrimPrefix(err.Error(), ErrPageNotAllowed.Error()+": "), Err: err}
	case errors.Is(err, ErrPageNoArticle):
		return &Error{Kind: Invalid, Msg: "url: " + strings.TrimPrefix(err.Error(), ErrPageNoArticle.Error()+": "), Err: err}
	default:
		return &Error{Kind: Unavailable, Msg: "could not read the page", Err: err}
	}
}
