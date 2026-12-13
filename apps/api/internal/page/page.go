// Package page reads a news article from its address (docs/adr/0047): the
// text, the title, the author, the section and the image, for POST /texts
// with {"url": ...}.
//
// Only sites on a list are read (PAGE_HOSTS, UOL by default), checked again
// at every redirect: the API does not fetch arbitrary addresses for whoever
// asks. What is read:
//
//  1. The metadata news sites put on their pages for search engines
//     (JSON-LD NewsArticle: headline, author, articleSection, image,
//     articleBody) and for sharing (og:title, og:image, og:description).
//  2. The article's paragraphs from the HTML: the element holding most
//     paragraph text, without menus, ads, captions, "leia também" and
//     related links. When the JSON-LD's articleBody is clearly longer, it
//     wins.
package page

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"golang.org/x/net/html/charset"

	"ultramedia/api/internal/app"
)

const (
	maxPageBytes = 5 << 20
	maxRedirects = 5
	// minArticleChars: less than this is not an article: a page for
	// subscribers shows only its opening, a gallery or a video only captions.
	minArticleChars = 400
	userAgent       = "Mozilla/5.0 (compatible; UltraMedia/1.0; listening app)"
)

// DefaultHosts are the sites read when PAGE_HOSTS is empty: UOL's, with
// their subdomains (noticias.uol.com.br, economia.uol.com.br...).
var DefaultHosts = []string{"uol.com.br"}

// Reader reads articles from the sites in Hosts and their subdomains.
type Reader struct {
	Hosts []string
	// Client is the HTTP client; nil for one with a 20-second timeout.
	// Its redirects are checked against Hosts whatever it sets.
	Client *http.Client
}

// New returns a reader for hosts, a comma-separated list; empty for
// DefaultHosts.
func New(hosts string) *Reader {
	r := &Reader{}
	for _, h := range strings.Split(hosts, ",") {
		if h = strings.Trim(strings.ToLower(strings.TrimSpace(h)), "."); h != "" {
			r.Hosts = append(r.Hosts, h)
		}
	}
	if len(r.Hosts) == 0 {
		r.Hosts = DefaultHosts
	}
	return r
}

// Allowed reports whether an address may be read, and why not.
func (r *Reader) Allowed(address string) error {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("%w: not a web address", app.ErrPageNotAllowed)
	}
	if u.User != nil || (u.Port() != "" && u.Port() != "80" && u.Port() != "443") {
		return fmt.Errorf("%w: not an address that can be read", app.ErrPageNotAllowed)
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	for _, h := range r.Hosts {
		if host == h || strings.HasSuffix(host, "."+h) {
			return nil
		}
	}
	return fmt.Errorf("%w: only pages of %s can be read", app.ErrPageNotAllowed, strings.Join(r.Hosts, ", "))
}

// Read fetches the page at address and returns its article.
func (r *Reader) Read(ctx context.Context, address string) (app.Page, error) {
	address = strings.TrimSpace(address)
	if err := r.Allowed(address); err != nil {
		return app.Page{}, err
	}
	doc, final, err := r.fetch(ctx, address)
	if err != nil {
		return app.Page{}, err
	}
	p := Extract(doc, final)
	if n := utf8.RuneCountInString(p.Text); n < minArticleChars {
		return p, fmt.Errorf("%w: the page has no article text (only %d characters): it may be for subscribers, "+
			"a gallery or a video", app.ErrPageNoArticle, n)
	}
	return p, nil
}

func (r *Reader) fetch(ctx context.Context, address string) (*html.Node, *url.URL, error) {
	client := http.Client{Timeout: 20 * time.Second}
	if r.Client != nil {
		client = *r.Client
	}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return errors.New("too many redirects")
		}
		return r.Allowed(req.URL.String())
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: not a web address", app.ErrPageNotAllowed)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("Accept-Language", "pt-BR,pt;q=0.9")
	resp, err := client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) && errors.Is(ue.Err, app.ErrPageNotAllowed) {
			return nil, nil, fmt.Errorf("%w: the page redirects to another site", app.ErrPageNotAllowed)
		}
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return nil, nil, errors.New("the site took too long to answer")
		}
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
			return nil, nil, fmt.Errorf("%w: the site answered %d: the page does not exist", app.ErrPageNoArticle, resp.StatusCode)
		}
		return nil, nil, fmt.Errorf("the site answered %d", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if ct != "" && !strings.Contains(ct, "html") {
		return nil, nil, fmt.Errorf("%w: the address is not a web page (%s)", app.ErrPageNoArticle, ct)
	}
	body, err := charset.NewReader(io.LimitReader(resp.Body, maxPageBytes), ct)
	if err != nil {
		return nil, nil, err
	}
	doc, err := html.Parse(body)
	if err != nil {
		return nil, nil, err
	}
	return doc, resp.Request.URL, nil
}

// ---- Reading the page ----

// Extract reads the article of a parsed page; address is where it came from.
func Extract(doc *html.Node, address *url.URL) app.Page {
	meta, jsonld, title := head(doc)
	a := article(jsonld)
	p := app.Page{
		URL:         address.String(),
		Title:       cleanTitle(first(a.headline, meta["og:title"], meta["twitter:title"], title)),
		Author:      first(a.author, meta["author"], meta["article:author"]),
		Section:     first(a.section, meta["article:section"], sectionOf(address)),
		Description: first(a.description, meta["og:description"], meta["description"]),
		ImageURL:    webAddress(first(a.image, meta["og:image"], meta["twitter:image"]), address),
	}
	paragraphs := body(doc)
	fromHTML := strings.Join(paragraphs, "\n\n")
	if fromLD := plainBody(a.body); utf8.RuneCountInString(fromLD) > utf8.RuneCountInString(fromHTML)*6/5+200 {
		p.Text = fromLD
	} else {
		p.Text = fromHTML
	}
	return p
}

// head collects the meta tags (by property or name, lowercased), the JSON-LD
// blocks and the <title>.
func head(doc *html.Node) (map[string]string, []string, string) {
	meta := map[string]string{}
	var jsonld []string
	var title string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.DataAtom {
			case atom.Meta:
				key := strings.ToLower(first(attr(n, "property"), attr(n, "name")))
				if content := strings.TrimSpace(attr(n, "content")); key != "" && content != "" && meta[key] == "" {
					meta[key] = content
				}
			case atom.Script:
				if strings.Contains(strings.ToLower(attr(n, "type")), "ld+json") && n.FirstChild != nil {
					jsonld = append(jsonld, n.FirstChild.Data)
				}
				return
			case atom.Title:
				if title == "" {
					title = text(n)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return meta, jsonld, title
}

type ldArticle struct {
	headline, author, section, description, image, body string
}

var articleTypes = []string{"NewsArticle", "Article", "ReportageNewsArticle", "AnalysisNewsArticle",
	"OpinionNewsArticle", "BlogPosting", "LiveBlogPosting", "ReviewNewsArticle"}

// article is the first JSON-LD object of an article type, wherever it is
// (alone, in an array, in an @graph).
func article(blocks []string) ldArticle {
	for _, b := range blocks {
		var v any
		if json.Unmarshal([]byte(b), &v) != nil {
			continue
		}
		if o := findArticle(v); o != nil {
			return ldArticle{
				headline:    str(o["headline"]),
				author:      names(o["author"]),
				section:     str(o["articleSection"]),
				description: str(o["description"]),
				image:       imageURL(o["image"]),
				body:        str(o["articleBody"]),
			}
		}
	}
	return ldArticle{}
}

func findArticle(v any) map[string]any {
	switch t := v.(type) {
	case []any:
		for _, x := range t {
			if o := findArticle(x); o != nil {
				return o
			}
		}
	case map[string]any:
		for _, ty := range strs(t["@type"]) {
			for _, want := range articleTypes {
				if ty == want {
					return t
				}
			}
		}
		if g, ok := t["@graph"]; ok {
			return findArticle(g)
		}
	}
	return nil
}

// str is a JSON-LD value as text: a string, or the first of a list.
func str(v any) string {
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(html.UnescapeString(t))
	case []any:
		for _, x := range t {
			if s := str(x); s != "" {
				return s
			}
		}
	case map[string]any:
		return str(t["name"])
	}
	return ""
}

func strs(v any) []string {
	switch t := v.(type) {
	case string:
		return []string{t}
	case []any:
		var out []string
		for _, x := range t {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// names joins the authors: "Ana Souza e Beto Lima".
func names(v any) string {
	var out []string
	add := func(s string) {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	switch t := v.(type) {
	case []any:
		for _, x := range t {
			add(str(x))
		}
	default:
		add(str(t))
	}
	switch len(out) {
	case 0:
		return ""
	case 1:
		return out[0]
	}
	return strings.Join(out[:len(out)-1], ", ") + " e " + out[len(out)-1]
}

func imageURL(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []any:
		for _, x := range t {
			if s := imageURL(x); s != "" {
				return s
			}
		}
	case map[string]any:
		return first(str(t["url"]), str(t["contentUrl"]))
	}
	return ""
}

// plainBody is a JSON-LD articleBody as paragraphs. It often comes as one
// block: then it is cut every few sentences.
func plainBody(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	if s == "" {
		return ""
	}
	var paragraphs []string
	for _, line := range strings.Split(s, "\n") {
		if line = oneLine(line); line != "" && !junk(line) {
			paragraphs = append(paragraphs, line)
		}
	}
	if len(paragraphs) > 1 {
		return strings.Join(paragraphs, "\n\n")
	}
	sentences := splitSentences(oneLine(s))
	var out []string
	for i := 0; i < len(sentences); i += 4 {
		out = append(out, strings.Join(sentences[i:min(i+4, len(sentences))], " "))
	}
	return strings.Join(out, "\n\n")
}

// splitSentences cuts after a full stop, a question or an exclamation mark
// followed by a space and a capital, a dash or a quote.
func splitSentences(s string) []string {
	rs := []rune(s)
	var out []string
	start := 0
	for i := 0; i+2 < len(rs); i++ {
		next := rs[i+2]
		if strings.ContainsRune(".!?", rs[i]) && rs[i+1] == ' ' && (unicode.IsUpper(next) || strings.ContainsRune("—«\"“", next)) {
			out = append(out, string(rs[start:i+1]))
			start = i + 2
		}
	}
	return append(out, string(rs[start:]))
}

// ---- The article's paragraphs ----

var skipTags = map[atom.Atom]bool{
	atom.Script: true, atom.Style: true, atom.Noscript: true, atom.Nav: true, atom.Aside: true, atom.Footer: true,
	atom.Header: true, atom.Form: true, atom.Figure: true, atom.Figcaption: true, atom.Iframe: true, atom.Button: true,
	atom.Svg: true, atom.Template: true, atom.Select: true,
}

// skipClass: a class or id with one of these is not part of the article.
var skipClass = regexp.MustCompile(`(?i)related|relacionad|leia-?mais|leia-?tamb|veja-?tamb|saiba-?mais|newsletter|` +
	`share|compartilh|social|comment|coment[aá]rio|advert|publicidade|banner|sponsor|patrocin|recommend|recomend|` +
	`most-read|mais-?lidas|breadcrumb|author-bio|caption|legenda|credito|crédito|paywall|subscribe|assine|` +
	`(^|[\s_-])ads?($|[\s_-])|toolbar|menu|sidebar|footer|header|cookie|modal|tags`)

// junk is a paragraph that is not the article's: calls to read more, to
// follow, credits.
var junkLine = regexp.MustCompile(`(?i)^(leia (também|mais)|veja (também|mais)|saiba mais|siga o|siga a|assine|` +
	`publicidade|imagem:|foto:|crédito:|credito:|reprodução|clique aqui|receba (as )?not[ií]cias|` +
	`participe d[oa] canal|entre no canal|ouça|assista)`)

func junk(s string) bool { return junkLine.MatchString(s) }

func skipped(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	if skipTags[n.DataAtom] || attr(n, "hidden") != "" || strings.EqualFold(attr(n, "aria-hidden"), "true") {
		return true
	}
	return skipClass.MatchString(attr(n, "class") + " " + attr(n, "id"))
}

// body finds the element holding most paragraph text and returns its
// paragraphs and subheadings, in order.
func body(doc *html.Node) []string {
	score := map[*html.Node]int{}
	var walk func(n *html.Node, hidden bool)
	walk = func(n *html.Node, hidden bool) {
		hidden = hidden || skipped(n)
		if !hidden && n.Type == html.ElementNode && n.DataAtom == atom.P {
			if t := text(n); utf8.RuneCountInString(t) >= 40 && !junk(t) {
				l := utf8.RuneCountInString(t)
				if n.Parent != nil {
					score[n.Parent] += l
					if n.Parent.Parent != nil {
						score[n.Parent.Parent] += l / 2
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, hidden)
		}
	}
	walk(doc, false)
	var best *html.Node
	for n, s := range score {
		if best == nil || s > score[best] {
			best = n
		}
	}
	if best == nil {
		return nil
	}
	var out []string
	var collect func(*html.Node)
	collect = func(n *html.Node) {
		if skipped(n) {
			return
		}
		if n.Type == html.ElementNode {
			switch n.DataAtom {
			case atom.P, atom.Blockquote:
				if t := text(n); t != "" && !junk(t) && (utf8.RuneCountInString(t) >= 25 || strings.ContainsAny(t, ".!?")) {
					out = append(out, t)
				}
				return
			case atom.H2, atom.H3:
				if t := text(n); t != "" && utf8.RuneCountInString(t) <= 120 && !junk(t) {
					out = append(out, "## "+t)
				}
				return
			case atom.Li:
				if t := text(n); utf8.RuneCountInString(t) >= 40 && !junk(t) {
					out = append(out, t)
				}
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			collect(c)
		}
	}
	collect(best)
	// A subheading with nothing after it (the end of the article) goes.
	for len(out) > 0 && strings.HasPrefix(out[len(out)-1], "## ") {
		out = out[:len(out)-1]
	}
	return out
}

// ---- Small helpers ----

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// text is an element's text on one line, without what is skipped inside it.
func text(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		switch {
		case n.Type == html.TextNode:
			b.WriteString(n.Data)
		case n.Type == html.ElementNode && (n.DataAtom == atom.Br):
			b.WriteString(" ")
		case n.Type == html.ElementNode && n.DataAtom != atom.Script && n.DataAtom != atom.Style && !(n.DataAtom != atom.P && skipped(n)):
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
		case n.Type == html.DocumentNode:
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
		}
	}
	walk(n)
	return oneLine(b.String())
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func first(values ...string) string {
	for _, v := range values {
		if v = oneLine(v); v != "" {
			return v
		}
	}
	return ""
}

// cleanTitle drops the site's name the titles end with: "... - UOL Notícias".
var siteSuffix = regexp.MustCompile(`\s+[-|–—]\s+[^-|–—]*\b(UOL|Folha)\b[^-|–—]*$`)

func cleanTitle(s string) string { return strings.TrimSpace(siteSuffix.ReplaceAllString(s, "")) }

// webAddress resolves an image's address against the page's; empty when it
// is not http(s).
func webAddress(s string, base *url.URL) string {
	if s == "" {
		return ""
	}
	u, err := base.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	return u.String()
}

// sections are the categories of UOL's sites, by subdomain or first path
// segment.
var sections = map[string]string{
	"noticias": "Notícias", "economia": "Economia", "esporte": "Esporte", "tilt": "Tecnologia",
	"tecnologia": "Tecnologia", "splash": "Entretenimento", "entretenimento": "Entretenimento",
	"universa": "Universa", "vivabem": "Saúde", "saude": "Saúde", "nossa": "Estilo de vida", "carros": "Carros",
	"educacao": "Educação", "cotidiano": "Cotidiano", "politica": "Política", "internacional": "Internacional",
	"ciencia": "Ciência", "ecoa": "Ecoa", "colunas": "Colunas", "opiniao": "Opinião", "podcasts": "Podcasts",
}

func sectionOf(u *url.URL) string {
	host := strings.ToLower(u.Hostname())
	if sub, _, ok := strings.Cut(host, "."); ok && sections[sub] != "" {
		return sections[sub]
	}
	for _, seg := range strings.Split(strings.Trim(u.Path, "/"), "/") {
		if s := sections[strings.ToLower(seg)]; s != "" {
			return s
		}
	}
	return ""
}
