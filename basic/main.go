package main

import (
	"flag"
	"log"

	"git.sr.ht/~foosoft/goldsmith"
	"git.sr.ht/~foosoft/goldsmith/devserver"
	"git.sr.ht/~foosoft/goldsmith/filters/condition"
	"git.sr.ht/~foosoft/goldsmith/plugins/frontmatter"
	"git.sr.ht/~foosoft/goldsmith/plugins/layout"
	"git.sr.ht/~foosoft/goldsmith/plugins/markdown"
	"git.sr.ht/~foosoft/goldsmith/plugins/minify"
)

type builder struct {
	dist bool
}

func (self *builder) Build(srcDir, dstDir, cacheDir string) {
	var gs goldsmith.Goldsmith
	errs := gs.Begin(srcDir).
		Chain(frontmatter.New()).
		Chain(markdown.New()).
		Chain(layout.New()).
		FilterPush(condition.New(self.dist)).
		Chain(minify.New()).
		FilterPop().
		End(dstDir)

	for _, err := range errs {
		log.Print(err)
	}
}

func main() {
	port := flag.Int("port", 8080, "server port")
	dist := flag.Bool("dist", false, "final dist mode")
	flag.Parse()

	devserver.DevServe(&builder{*dist}, *port, "content", "build", "cache")
}
