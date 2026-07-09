//go:build ignore

// Sample PDF generator.
//
// Produces valid, uncompressed single-file PDFs (correct xref offsets) so the
// backend's best-effort metadata extractor can read them and browsers can
// render them natively. Run from pdf/backend:
//
//	go run samples/gen/main.go
//
// Uncompressed on purpose: keeps the files human-inspectable and lets the
// pure-Go pdfinfo extractor find /Info and /Count without inflating streams.
package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

// block is one laid-out line of text (or blank spacer when text == "").
type block struct {
	text string
	size float64
	bold bool
	gap  float64 // extra vertical gap after this line, in points
}

type builder struct{ blocks []block }

func main() {
	if err := os.MkdirAll("samples/pdf", 0o755); err != nil {
		panic(err)
	}
	write("samples/pdf/report.pdf", buildReport())
	write("samples/pdf/whitepaper.pdf", buildWhitepaper())
	write("samples/pdf/letter.pdf", buildLetter())
}

func write(path string, data []byte) {
	if err := os.WriteFile(path, data, 0o644); err != nil {
		panic(err)
	}
	fmt.Printf("wrote %s (%d bytes)\n", path, len(data))
}

// ---- content helpers ------------------------------------------------------

func (b *builder) heading1(s string) { b.blocks = append(b.blocks, block{s, 22, true, 10}) }
func (b *builder) heading2(s string) { b.blocks = append(b.blocks, block{s, 14, true, 5}) }
func (b *builder) small(s string)    { b.blocks = append(b.blocks, block{s, 10, false, 6}) }
func (b *builder) space()            { b.blocks = append(b.blocks, block{"", 6, false, 0}) }

func (b *builder) para(s string) {
	lines := wrap(s, 92)
	for i, l := range lines {
		gap := 0.0
		if i == len(lines)-1 {
			gap = 7
		}
		b.blocks = append(b.blocks, block{l, 11, false, gap})
	}
}

func (b *builder) bullet(s string) {
	lines := wrap(s, 88)
	for i, l := range lines {
		text := "  - " + l
		if i > 0 {
			text = "    " + l
		}
		b.blocks = append(b.blocks, block{text, 11, false, 1})
	}
}

func wrap(s string, max int) []string {
	words := strings.Fields(s)
	var lines []string
	cur := ""
	for _, w := range words {
		switch {
		case cur == "":
			cur = w
		case len(cur)+1+len(w) <= max:
			cur += " " + w
		default:
			lines = append(lines, cur)
			cur = w
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	return lines
}

// ---- PDF assembly ---------------------------------------------------------

func esc(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "(", "\\(")
	s = strings.ReplaceAll(s, ")", "\\)")
	return s
}

type meta struct{ title, author, subject string }

func build(m meta, b *builder) []byte {
	const (
		marginX = 72.0
		top     = 720.0
		bottom  = 72.0
	)

	// Flow blocks into page content streams.
	var pages []string
	var cur bytes.Buffer
	y := top
	flushPage := func() {
		pages = append(pages, cur.String())
		cur.Reset()
		y = top
	}
	for _, bl := range b.blocks {
		lineH := bl.size*1.35 + bl.gap
		if y-lineH < bottom {
			flushPage()
		}
		if bl.text != "" {
			font := "F1"
			if bl.bold {
				font = "F2"
			}
			fmt.Fprintf(&cur, "BT /%s %.0f Tf %.0f %.2f Td (%s) Tj ET\n",
				font, bl.size, marginX, y, esc(bl.text))
		}
		y -= lineH
	}
	pages = append(pages, cur.String())
	if len(pages) == 0 {
		pages = []string{""}
	}
	nPages := len(pages)

	// Object numbers: 1 Catalog, 2 Pages, 3 F1, 4 F2, 5 Info,
	// then per page i: page = 6+2i, content = 7+2i.
	total := 5 + nPages*2
	offsets := make([]int, total+1)

	var buf bytes.Buffer
	writeObj := func(num int, inner string) {
		offsets[num] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", num, inner)
	}

	buf.WriteString("%PDF-1.7\n%\xE2\xE3\xCF\xD3\n")

	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")

	var kids strings.Builder
	for i := 0; i < nPages; i++ {
		if i > 0 {
			kids.WriteByte(' ')
		}
		fmt.Fprintf(&kids, "%d 0 R", 6+2*i)
	}
	writeObj(2, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids.String(), nPages))
	writeObj(3, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	writeObj(4, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold >>")
	writeObj(5, fmt.Sprintf(
		"<< /Title (%s) /Author (%s) /Subject (%s) /Creator (office-file-app sample generator) /Producer (office-file-app) /CreationDate (D:20260703000000Z) >>",
		esc(m.title), esc(m.author), esc(m.subject)))

	for i := 0; i < nPages; i++ {
		pageNum := 6 + 2*i
		contentNum := 7 + 2*i
		writeObj(pageNum, fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents %d 0 R "+
				"/Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> >>", contentNum))
		content := pages[i]
		writeObj(contentNum, fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content))
	}

	// Cross-reference table (20-byte entries).
	xrefOff := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", total+1)
	buf.WriteString("0000000000 65535 f \n")
	for num := 1; num <= total; num++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[num])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R /Info 5 0 R >>\nstartxref\n%d\n%%%%EOF\n",
		total+1, xrefOff)

	return buf.Bytes()
}

// ---- documents ------------------------------------------------------------

func buildReport() []byte {
	b := &builder{}
	b.heading1("Annual Business Review 2026")
	b.small("Prepared by the Strategy & Finance Team  |  Confidential")
	b.space()
	b.heading2("Executive Summary")
	b.para("FY2026 delivered record-breaking results across all business units. Total revenue reached $47.3M, a 31% increase year-over-year. Operating margin expanded to 28.4%, the highest in company history, while customer churn fell to a record low of 2.1%.")
	b.para("Growth was broad-based: the Platform SaaS line grew 32%, Professional Services 28%, and the Marketplace an outstanding 53%. International expansion, particularly across EMEA and APAC, was the primary engine of this performance.")
	b.heading2("Revenue Performance")
	b.para("North America remained the largest market at $21.4M (+22%), driven by a 40% increase in the enterprise segment. EMEA was the fastest-growing region at $14.2M (+41%), led by new channel partnerships in Germany and enterprise expansion in the UK financial services vertical.")
	b.para("APAC contributed $8.9M (+38%) following the opening of the Japan office in Q3 and the expansion of the Singapore hub. Latin America, though still emerging, grew 19% to $2.8M with a successful pilot program in Brazil.")
	b.heading2("Cost Structure and Margins")
	b.para("Total operating expenses were $33.8M, or 71.5% of revenue, down from 76.2% in FY2025. Research and development accounted for $12.1M as headcount grew 18%, offset by a reduction in external contractors. Sales and marketing spend of $11.4M produced a 15% improvement in customer acquisition cost thanks to a content-led growth strategy.")
	b.heading2("Key Risks")
	b.bullet("Competitor price pressure in the mid-market segment remains the highest-severity risk; mitigation focuses on platform stickiness and deeper integrations.")
	b.bullet("Talent attrition in specialized ML roles is a medium risk, addressed through refreshed equity vesting and targeted retention bonuses.")
	b.bullet("Regulatory change, notably the EU AI Act, is being tracked by a dedicated compliance task force with counsel retained in Brussels.")
	b.heading2("FY2027 Outlook")
	b.para("Management guides to $61-65M in revenue with operating margin expanding to 30-32%. Investment priorities are AI-native product features, Latin American market expansion, and enterprise security certifications including SOC 2 Type II and ISO 27001.")
	b.para("The board has approved a capital allocation plan that balances continued growth investment with the company's first share buyback program, reflecting confidence in sustained free cash flow generation.")
	return build(meta{"Annual Business Review 2026", "Strategy & Finance Team", "FY2026 performance review"}, b)
}

func buildWhitepaper() []byte {
	b := &builder{}
	b.heading1("Understanding the PDF Format")
	b.small("A Technical Whitepaper  |  office-file-app documentation series")
	b.space()
	b.heading2("1. Introduction")
	b.para("The Portable Document Format (PDF) was designed to reproduce the exact appearance of a printed page across any device or operating system. Unlike editable formats that preserve logical structure, a PDF fixes layout by placing text and graphics at explicit coordinates. This whitepaper summarizes the structure of a PDF file and the practical consequences for text extraction.")
	b.heading2("2. File Structure")
	b.para("A PDF file consists of four parts: a header declaring the version, a body of numbered indirect objects, a cross-reference table recording the byte offset of every object, and a trailer that points to the document root and the cross-reference table. Readers begin at the end of the file, locate the cross-reference table, and then navigate from the catalog through the page tree to individual pages.")
	b.heading2("3. Objects")
	b.para("The body is built from eight basic object types: booleans, numbers, strings, names, arrays, dictionaries, streams, and null. Dictionaries and streams carry the bulk of the content. Streams hold large binary data such as page content, embedded fonts, and images, and are usually compressed with a filter such as FlateDecode.")
	b.heading2("4. Why Text Extraction Is Hard")
	b.para("Because PDF describes drawing operations rather than logical text, extracting a document's words is surprisingly difficult. Spaces between words may be represented by numeric spacing adjustments rather than actual space characters. The drawing order does not necessarily match the reading order, especially in multi-column layouts. And without a ToUnicode mapping, character codes cannot be reliably converted back to Unicode, producing garbled output.")
	b.bullet("Word boundaries must be inferred from positioning operators.")
	b.bullet("Reading order must be reconstructed from coordinates.")
	b.bullet("Logical structure such as headings and paragraphs generally does not exist unless the PDF is tagged.")
	b.bullet("Scanned documents contain no text at all and require OCR.")
	b.heading2("5. Practical Guidance")
	b.para("For visual preview, the most reliable strategy is not to convert the PDF at all, but to delegate rendering to the browser's native viewer or to a library such as PDF.js. Server-side processing is better reserved for metadata extraction, page counting, and file manipulation, where dependency-light libraries perform well.")
	b.heading2("6. Conclusion")
	b.para("PDF's fixed-layout design is both its greatest strength and the root of every difficulty in reprocessing it. Understanding the object model, the cross-reference mechanism, and the content stream is essential for anyone building tools that read, render, or transform PDF documents.")
	return build(meta{"Understanding the PDF Format", "office-file-app", "PDF technical whitepaper"}, b)
}

func buildLetter() []byte {
	b := &builder{}
	b.small("Acme Corporation  |  500 Market Street, San Francisco, CA 94105")
	b.space()
	b.small("July 3, 2026")
	b.space()
	b.para("Ms. Jane Smith")
	b.para("Director of Operations")
	b.para("Bright Labs, Inc.")
	b.space()
	b.heading2("Re: Partnership Agreement Renewal")
	b.para("Dear Ms. Smith,")
	b.para("Thank you for your continued partnership over the past three years. I am writing to formally propose the renewal of our agreement for an additional two-year term, effective September 1, 2026, under mutually improved commercial terms.")
	b.para("Over the course of our collaboration, our joint customers have realized substantial value. Combined deployments have grown by 240%, and satisfaction scores across the shared account base have consistently exceeded ninety percent. We believe there is significant opportunity to build on this momentum.")
	b.para("The enclosed proposal outlines three principal changes: an expanded volume discount schedule, joint go-to-market investment in the EMEA region, and a dedicated technical liaison to accelerate integration work. We are confident these terms reflect the strength of our relationship and our shared ambitions for the coming years.")
	b.para("I would welcome the opportunity to discuss this proposal at your convenience. Please do not hesitate to contact me directly should you have any questions.")
	b.space()
	b.para("Sincerely,")
	b.space()
	b.para("Robert Chen")
	b.para("Vice President, Business Development")
	b.para("Acme Corporation")
	return build(meta{"Partnership Agreement Renewal", "Robert Chen", "Business letter"}, b)
}
