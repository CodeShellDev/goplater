package html

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
)

var FuncSet = plugins.NewFuncSet(htmlDecodeFunc, htmlDocFindAllFunc, htmlDocFindFunc, htmlFindFunc, htmlFindAllFunc, htmlTextFunc, htmlAttrFunc, htmlInnerFunc)

// Decodes html into a document.
//
// @param html string
// @returns *goquery.Document
// @returns error
var htmlDecodeFunc = plugins.NewFunc("htmlDecode", htmlDecode)

func htmlDecode(_ *gplt.Runtime, _ *gplt.Context, str string) (*goquery.Document, error)  {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(str))

	return doc, err
}

// Finds elements in document by selector (using [goquery.Find](https://pkg.go.dev/github.com/PuerkitoBio/goquery#Selection.Find)).
//
// @param doc *goquery.Document
// @param selector string
// @returns []*goquery.Selection
// @returns error
var htmlDocFindAllFunc = plugins.NewFunc("htmlDocFindAll", htmlDocFindAll)

func htmlDocFindAll(_ *gplt.Runtime, _ *gplt.Context, doc *goquery.Document, selector string) []*goquery.Selection	{
	all := []*goquery.Selection{}

	doc.Find(selector).Each(func(i int, s *goquery.Selection) {
		all = append(all, s)
	})

	return all
}

// Finds element in document by selector (using [goquery.Find](https://pkg.go.dev/github.com/PuerkitoBio/goquery#Selection.Find)).
//
// @param doc *goquery.Document
// @param selector string
// @returns *goquery.Selection
// @returns error
var htmlDocFindFunc = plugins.NewFunc("htmlDocFind", htmlDocFind)

func htmlDocFind(_ *gplt.Runtime, _ *gplt.Context, doc *goquery.Document, selector string) *goquery.Selection  {
	return doc.Find(selector).First()
}

// Finds elements in element by selector (using [goquery.Find](https://pkg.go.dev/github.com/PuerkitoBio/goquery#Selection.Find)).
//
// @param doc *goquery.Document
// @param selector string
// @returns []*goquery.Selection
// @returns error
var htmlFindAllFunc = plugins.NewFunc("htmlFindAll", htmlFindAll)

func htmlFindAll(_ *gplt.Runtime, _ *gplt.Context, el *goquery.Selection, selector string) []*goquery.Selection	 {
	all := []*goquery.Selection{}

	el.Find(selector).Each(func(i int, s *goquery.Selection) {
		all = append(all, s)
	})

	return all
}


// Finds element in element by selector (using [goquery.Find](https://pkg.go.dev/github.com/PuerkitoBio/goquery#Selection.Find)).
//
// @param doc *goquery.Document
// @param selector string
// @returns *goquery.Selection
// @returns error
var htmlFindFunc = plugins.NewFunc("htmlFind", htmlFind)

func htmlFind(_ *gplt.Runtime, _ *gplt.Context, el *goquery.Selection, selector string) *goquery.Selection	{
	return el.Find(selector).First()
}

// Returns the elements text content.
//
// @param el *goquery.Selection
// @returns string
var htmlTextFunc = plugins.NewFunc("htmlText", htmlText)

func htmlText(_ *gplt.Runtime, _ *gplt.Context, el *goquery.Selection) string  {
	return el.Text()
}

// Returns an elements attribute content.
//
// @param el *goquery.Selection
// @param attr string
// @returns string
var htmlAttrFunc = plugins.NewFunc("htmlAttr", htmlAttr)

func htmlAttr(_ *gplt.Runtime, _ *gplt.Context, el *goquery.Selection, attr string) string	{
	val, _ := el.Attr(attr)

	return val
}

// Returns the elements inner html.
//
// @param el *goquery.Selection
// @returns string
var htmlInnerFunc = plugins.NewFunc("htmlInner", htmlInner)

func htmlInner(_ *gplt.Runtime, _ *gplt.Context, el *goquery.Selection) string	{
	val, _ := el.Html()

	return val
}