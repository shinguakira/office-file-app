package converter

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"strings"
)

// ConvertDocxToHTML converts a .docx reader into an HTML string.
func ConvertDocxToHTML(r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("reading upload: %w", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("not a valid .docx file (zip open failed): %w", err)
	}

	var docXML []byte
	for _, f := range zr.File {
		normalized := strings.ReplaceAll(f.Name, "\\", "/")
		if normalized == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				return "", fmt.Errorf("opening document.xml: %w", err)
			}
			docXML, err = io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return "", err
			}
			break
		}
	}
	if docXML == nil {
		return "", fmt.Errorf("word/document.xml not found — is this a .docx file?")
	}

	return parseDocument(bytes.NewReader(docXML))
}

// parser holds all mutable state during the streaming XML parse.
type parser struct {
	out strings.Builder

	// nesting depths
	bodyDepth int
	pDepth    int
	pPrDepth  int
	rDepth    int
	rPrDepth  int
	tDepth    int
	tblDepth  int
	trDepth   int
	tcDepth   int

	// paragraph state (reset on each <w:p>)
	pStyle   string
	numId    string
	ilvl     string
	pTagOpen bool

	// run state (reset on each <w:r>)
	runBuf    strings.Builder
	bold      bool
	italic    bool
	underline bool
	strike    bool
}

func parseDocument(r io.Reader) (string, error) {
	p := &parser{}
	p.out.WriteString(`<div class="docx-preview">`)

	dec := xml.NewDecoder(r)
	dec.Strict = false

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			// skip malformed tokens and continue
			continue
		}
		switch t := tok.(type) {
		case xml.StartElement:
			p.onStart(t)
		case xml.EndElement:
			p.onEnd(t)
		case xml.CharData:
			p.onChar(t)
		}
	}

	p.out.WriteString(`</div>`)
	return p.out.String(), nil
}

// attrVal returns the value of the first attribute with the given local name.
func attrVal(t xml.StartElement, local string) string {
	for _, a := range t.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

// styleToTag maps an OOXML paragraph style name to an HTML tag.
func styleToTag(style string) string {
	switch strings.ToLower(style) {
	case "heading1", "1":
		return "h1"
	case "heading2", "2":
		return "h2"
	case "heading3", "3":
		return "h3"
	case "heading4", "4":
		return "h4"
	case "heading5", "5":
		return "h5"
	case "heading6", "6":
		return "h6"
	default:
		return "p"
	}
}

func (p *parser) ensurePTagOpen() {
	if p.pTagOpen {
		return
	}
	tag := styleToTag(p.pStyle)
	if p.numId != "" {
		// List item: indent via data attribute, use <p> with class
		level := p.ilvl
		if level == "" {
			level = "0"
		}
		p.out.WriteString(fmt.Sprintf(`<p class="list-item" data-level="%s">`, level))
	} else {
		p.out.WriteString("<" + tag + ">")
	}
	p.pTagOpen = true
}

func (p *parser) flushRun() {
	text := p.runBuf.String()
	p.runBuf.Reset()
	if text == "" {
		return
	}
	p.ensurePTagOpen()
	if p.bold {
		p.out.WriteString("<strong>")
	}
	if p.italic {
		p.out.WriteString("<em>")
	}
	if p.underline {
		p.out.WriteString("<u>")
	}
	if p.strike {
		p.out.WriteString("<s>")
	}
	p.out.WriteString(html.EscapeString(text))
	if p.strike {
		p.out.WriteString("</s>")
	}
	if p.underline {
		p.out.WriteString("</u>")
	}
	if p.italic {
		p.out.WriteString("</em>")
	}
	if p.bold {
		p.out.WriteString("</strong>")
	}
}

func (p *parser) onStart(t xml.StartElement) {
	switch t.Name.Local {
	case "body":
		p.bodyDepth++

	case "p":
		p.pDepth++
		p.pStyle = ""
		p.numId = ""
		p.ilvl = "0"
		p.pTagOpen = false

	case "pPr":
		p.pPrDepth++

	case "pStyle":
		if p.pPrDepth > 0 {
			p.pStyle = attrVal(t, "val")
		}

	case "numId":
		if p.pPrDepth > 0 {
			p.numId = attrVal(t, "val")
			// "0" means no list
			if p.numId == "0" {
				p.numId = ""
			}
		}

	case "ilvl":
		if p.pPrDepth > 0 {
			p.ilvl = attrVal(t, "val")
		}

	case "r":
		if p.pDepth > 0 {
			p.rDepth++
			p.runBuf.Reset()
			p.bold = false
			p.italic = false
			p.underline = false
			p.strike = false
		}

	case "rPr":
		p.rPrDepth++

	case "b":
		// Only set bold when inside a run's rPr (not pPr's rPr for paragraph mark)
		if p.rPrDepth > 0 && p.rDepth > 0 && attrVal(t, "val") != "0" {
			p.bold = true
		}

	case "i":
		if p.rPrDepth > 0 && p.rDepth > 0 && attrVal(t, "val") != "0" {
			p.italic = true
		}

	case "u":
		if p.rPrDepth > 0 && p.rDepth > 0 {
			val := attrVal(t, "val")
			if val != "" && val != "none" {
				p.underline = true
			}
		}

	case "strike", "dstrike":
		if p.rPrDepth > 0 && p.rDepth > 0 && attrVal(t, "val") != "0" {
			p.strike = true
		}

	case "t":
		if p.rDepth > 0 {
			p.tDepth++
		}

	case "br":
		if p.rDepth > 0 {
			bType := attrVal(t, "type")
			if bType == "page" {
				p.flushRun()
				p.out.WriteString(`<div class="page-break"></div>`)
			} else {
				p.runBuf.WriteString("\n")
			}
		}

	case "tab":
		if p.rDepth > 0 {
			p.runBuf.WriteString("\t")
		}

	case "tbl":
		p.tblDepth++
		p.out.WriteString(`<table class="docx-table"><tbody>`)

	case "tr":
		p.trDepth++
		p.out.WriteString("<tr>")

	case "tc":
		p.tcDepth++
		p.out.WriteString("<td>")
	}
}

func (p *parser) onEnd(t xml.EndElement) {
	switch t.Name.Local {
	case "body":
		p.bodyDepth--

	case "p":
		if p.pDepth > 0 {
			p.flushRun()
			if p.pTagOpen {
				tag := styleToTag(p.pStyle)
				if p.numId != "" {
					p.out.WriteString("</p>")
				} else {
					p.out.WriteString("</" + tag + ">")
				}
				p.pTagOpen = false
			} else {
				// empty paragraph — emit spacer
				p.out.WriteString(`<p class="empty-para"></p>`)
			}
			p.pDepth--
		}

	case "pPr":
		p.pPrDepth--

	case "r":
		if p.rDepth > 0 {
			p.flushRun()
			p.rDepth--
		}

	case "rPr":
		p.rPrDepth--

	case "t":
		if p.tDepth > 0 {
			p.tDepth--
		}

	case "tbl":
		p.tblDepth--
		p.out.WriteString("</tbody></table>")

	case "tr":
		p.trDepth--
		p.out.WriteString("</tr>")

	case "tc":
		p.tcDepth--
		p.out.WriteString("</td>")
	}
}

func (p *parser) onChar(data xml.CharData) {
	if p.tDepth > 0 && p.rDepth > 0 {
		p.runBuf.WriteString(string(data))
	}
}
