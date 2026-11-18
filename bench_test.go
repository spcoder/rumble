package rumble

import (
	"context"
	"io"
	"strconv"
	"testing"
)

type benchRow struct {
	ID     int
	Name   string
	Email  string
	Active bool
}

func benchRows(n int) []benchRow {
	rows := make([]benchRow, n)
	for i := range rows {
		rows[i] = benchRow{
			ID:     i,
			Name:   "User <" + strconv.Itoa(i) + ">",
			Email:  "user" + strconv.Itoa(i) + "@example.com",
			Active: i%2 == 0,
		}
	}
	return rows
}

func benchPage(rows []benchRow) Hypertext {
	return Html(Lang("en"),
		Header(Nav(Class("nav"), A(Href("/"), "Home"), A(Href("/users"), "Users"))),
		Div(Class("container"), Id("main"),
			H1("Users"),
			Table(Class("table"),
				THead(Tr(Th("ID"), Th("Name"), Th("Email"), Th("Actions"))),
				TBody(
					ForEach(rows, func(r benchRow) Hypertext {
						return Tr(Id("row-"+strconv.Itoa(r.ID)), Class("row"), ClassWhen(r.Active, "active"),
							Td(r.ID),
							Td(r.Name),
							Td(A(Href("mailto:"+r.Email), r.Email)),
							Td(Button(HxPost("/users/"+strconv.Itoa(r.ID)+"/toggle"), HxTarget("closest tr"), HxSwap("outerHTML"), "Toggle")),
						)
					}),
				),
			),
		),
		Footer(P(Small("footer"))),
	)
}

func benchDeep(depth int) Hypertext {
	h := Span("leaf")
	for i := 0; i < depth; i++ {
		h = Div(Class("level"), "some text ", h)
	}
	return h
}

// BenchmarkPageString builds a page with a 100-row table and renders it to a string.
func BenchmarkPageString(b *testing.B) {
	rows := benchRows(100)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = benchPage(rows).String()
	}
}

// BenchmarkPageRender builds the same page and writes it to an io.Writer.
func BenchmarkPageRender(b *testing.B) {
	rows := benchRows(100)
	ctx := context.Background()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = benchPage(rows).Render(ctx, io.Discard)
	}
}

// BenchmarkDeepNesting builds 200 nested divs and renders them to a string.
func BenchmarkDeepNesting(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = benchDeep(200).String()
	}
}
