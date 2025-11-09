package main

import (
	"flag"
	"log"

	"go.foosoft.net/goldsmith"
	"go.foosoft.net/goldsmith/devserver"
	"go.foosoft.net/goldsmith/plugins/absolute"
	"go.foosoft.net/goldsmith/plugins/breadcrumbs"
	"go.foosoft.net/goldsmith/plugins/collection"
	"go.foosoft.net/goldsmith/plugins/document"
	"go.foosoft.net/goldsmith/plugins/frontmatter"
	"go.foosoft.net/goldsmith/plugins/index"
	"go.foosoft.net/goldsmith/plugins/layout"
	"go.foosoft.net/goldsmith/plugins/markdown"
	"go.foosoft.net/goldsmith/plugins/summary"
	"go.foosoft.net/goldsmith/plugins/syntax"
	"go.foosoft.net/goldsmith/plugins/tags"
	"go.foosoft.net/goldsmith/plugins/thumbnail"
	"github.com/PuerkitoBio/goquery"
)

func fixup(file *goldsmith.File, doc *goquery.Document) error {
	doc.Find("table").AddClass("table").Find("thead").AddClass("thead-light")
	doc.Find("blockquote").AddClass("blockquote")
	doc.Find("img[src*='thumb']").Each(func(i int, s *goquery.Selection) {
		thumbLink := s.ParentFiltered("a")
		thumbLink.AddClass("img-thumbnail", "img-thumbnail-inline")
		thumbLink.SetAttr("data-title", s.AttrOr("alt", ""))
		thumbLink.SetAttr("data-toggle", "lightbox")
		thumbLink.SetAttr("data-gallery", "gallery")
	})

	return nil
}

type builder struct{}

func (self *builder) Build(contentDir, buildDir, cacheDir string) {
	tagMeta := map[string]interface{}{
		"Area":        "tags",
		"CrumbParent": "tags",
		"Layout":      "tag",
	}

	indexMeta := map[string]interface{}{
		"Layout": "index",
	}

	gs := goldsmith.Goldsmith{CacheDir: cacheDir}
	errs := gs.Begin(contentDir).
		Chain(frontmatter.New()).
		Chain(markdown.New()).
		Chain(summary.New()).
		Chain(collection.New()).
		Chain(index.New(indexMeta)).
		Chain(tags.New().IndexMeta(tagMeta)).
		Chain(breadcrumbs.New()).
		Chain(layout.New()).
		Chain(syntax.New().Placement(syntax.PlaceInline)).
		Chain(document.New(fixup)).
		Chain(thumbnail.New()).
		Chain(absolute.New()).
		End(buildDir)

	for _, err := range errs {
		log.Print(err)
	}
}

func main() {
	port := flag.Int("port", 8080, "server port")
	flag.Parse()

	devserver.DevServe(new(builder), *port, "content", "build", "cache")
}
