package billhub

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

type ParsedPDFReceipt struct {
	Category   string        `json:"category"`
	Title      string        `json:"title"`
	Account    string        `json:"account"`
	Period     string        `json:"period"`
	Amount     string        `json:"amount"`
	DueDate    string        `json:"dueDate"`
	Items      []ReceiptItem `json:"items"`
	Notes      string        `json:"notes"`
	Confidence string        `json:"confidence"`
	RawPreview string        `json:"rawPreview,omitempty"`
}

var (
	rePDFObject     = regexp.MustCompile(`(?s)(\d+)\s+\d+\s+obj\b(.*?)endobj`)
	reObjStream     = regexp.MustCompile(`(?s)<<(.*?)>>\s*stream\r?\n(.*?)\r?\nendstream`)
	reFontRef       = regexp.MustCompile(`/([A-Za-z0-9_.-]+)\s+(\d+)\s+\d+\s+R`)
	reToUnicodeRef  = regexp.MustCompile(`/ToUnicode\s+(\d+)\s+\d+\s+R`)
	reDescendantRef = regexp.MustCompile(`/DescendantFonts\s*\[\s*(\d+)\s+\d+\s+R`)
	reBfCharBlock   = regexp.MustCompile(`(?s)beginbfchar(.*?)endbfchar`)
	reBfCharEntry   = regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>`)
	reBfRangeBlock  = regexp.MustCompile(`(?s)beginbfrange(.*?)endbfrange`)
	reBfRangeLine   = regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>\s*(?:<([0-9A-Fa-f]+)>|\[([^\]]+)\])`)
	reHexToken      = regexp.MustCompile(`<([0-9A-Fa-f]+)>`)
	reBTBlock       = regexp.MustCompile(`(?s)\bBT\b(.*?)\bET\b`)
	reTextToken     = regexp.MustCompile(`(?s)/([A-Za-z0-9_.-]+)\s+(-?\d+(?:\.\d+)?)\s+Tf|(-?\d+(?:\.\d+)?)\s+(-?\d+(?:\.\d+)?)\s+(-?\d+(?:\.\d+)?)\s+(-?\d+(?:\.\d+)?)\s+(-?\d+(?:\.\d+)?)\s+(-?\d+(?:\.\d+)?)\s+Tm|(-?\d+(?:\.\d+)?)\s+(-?\d+(?:\.\d+)?)\s+T[dD]|\[(.*?)\]\s*TJ|<([0-9A-Fa-f]+)>\s*Tj|\(([^)\\]*(?:\\.[^)\\]*)*)\)\s*Tj|T\*`)
	reTJPart        = regexp.MustCompile(`<([0-9A-Fa-f]+)>|\(([^)\\]*(?:\\.[^)\\]*)*)\)|(-?\d+(?:\.\d+)?)`)
	reMultiSpace    = regexp.MustCompile(`[ \t]+`)
	reMultiNewline  = regexp.MustCompile(`\n{3,}`)
	reDateISOInName = regexp.MustCompile(`(20\d{2})-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])`)
	reMoneyVal      = regexp.MustCompile(`(\d{1,3}(?:[\s\x{00a0}]\d{3})*[.,]\d{2}|\d+[.,]\d{2})`)
	reKwhVal        = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*квт`)
	reMonthYear     = regexp.MustCompile(`([а-яё]{3,10})\s+(20\d{2})`)
	reDateRange     = regexp.MustCompile(`(\d{2})\.(\d{2})\.(\d{2,4})\s*[-–—]\s*(\d{2})\.(\d{2})\.(\d{2,4})`)
)

func decodeUTF16BEHex(h string) string {
	b, err := hex.DecodeString(h)
	if err != nil || len(b) == 0 {
		return ""
	}
	if len(b)%2 == 1 {
		b = append([]byte{0}, b...)
	}
	u16 := make([]uint16, len(b)/2)
	for i := 0; i < len(b); i += 2 {
		u16[i/2] = uint16(b[i])<<8 | uint16(b[i+1])
	}
	return string(utf16.Decode(u16))
}

func parseCMap(data []byte) map[uint16]string {
	cmap := make(map[uint16]string)
	s := string(data)
	for _, blk := range reBfCharBlock.FindAllStringSubmatch(s, -1) {
		for _, m := range reBfCharEntry.FindAllStringSubmatch(blk[1], -1) {
			code, err := strconv.ParseUint(m[1], 16, 16)
			if err != nil {
				continue
			}
			if decoded := decodeUTF16BEHex(m[2]); decoded != "" {
				cmap[uint16(code)] = decoded
			}
		}
	}
	for _, blk := range reBfRangeBlock.FindAllStringSubmatch(s, -1) {
		for _, m := range reBfRangeLine.FindAllStringSubmatch(blk[1], -1) {
			start, err1 := strconv.ParseUint(m[1], 16, 16)
			end, err2 := strconv.ParseUint(m[2], 16, 16)
			if err1 != nil || err2 != nil || end < start || end-start > MaxPDFBfRangeSpan {
				continue
			}
			if m[3] != "" {
				base, err := strconv.ParseUint(m[3], 16, 32)
				if err != nil {
					continue
				}
				for c := start; c <= end; c++ {
					cmap[uint16(c)] = string(rune(base + (c - start)))
				}
			} else if m[4] != "" {
				hexItems := reHexToken.FindAllStringSubmatch(m[4], -1)
				for i, hm := range hexItems {
					c := start + uint64(i)
					if c > end {
						break
					}
					if decoded := decodeUTF16BEHex(hm[1]); decoded != "" {
						cmap[uint16(c)] = decoded
					}
				}
			}
		}
	}
	return cmap
}

func decodePDFHexText(hexStr string, cmap map[uint16]string) string {
	b, err := hex.DecodeString(hexStr)
	if err != nil || len(b) == 0 {
		return ""
	}
	if len(cmap) > 0 && len(b)%2 == 0 {
		var sb strings.Builder
		matched := 0
		for i := 0; i < len(b); i += 2 {
			code := uint16(b[i])<<8 | uint16(b[i+1])
			if s, ok := cmap[code]; ok {
				sb.WriteString(s)
				matched++
			} else if code >= 32 && code < 127 {
				sb.WriteByte(byte(code))
			}
		}
		if matched > 0 {
			return sb.String()
		}
	}
	if len(cmap) > 0 {
		var sb strings.Builder
		matched := 0
		for _, c := range b {
			if s, ok := cmap[uint16(c)]; ok {
				sb.WriteString(s)
				matched++
			} else if c >= 32 && c < 127 {
				sb.WriteByte(c)
			}
		}
		if matched > 0 {
			return sb.String()
		}
	}
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		return decodeUTF16BEHex(hexStr[4:])
	}
	var sb strings.Builder
	for _, c := range b {
		if c >= 32 && c < 127 {
			sb.WriteByte(c)
		}
	}
	return sb.String()
}

func decodePDFLiteral(raw string) string {
	var sb strings.Builder
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\\' && i+1 < len(raw) {
			i++
			switch raw[i] {
			case 'n':
				sb.WriteByte('\n')
			case 'r':
				sb.WriteByte('\r')
			case 't':
				sb.WriteByte('\t')
			case '(', ')', '\\':
				sb.WriteByte(raw[i])
			default:
				sb.WriteByte(raw[i])
			}
		} else {
			sb.WriteByte(raw[i])
		}
	}
	return sb.String()
}

func decompressObjStream(body []byte, remainingBudget *int64) ([]byte, bool) {
	m := reObjStream.FindSubmatch(body)
	if len(m) < 3 {
		return nil, false
	}
	hdr := string(m[1])
	raw := m[2]
	if strings.Contains(hdr, "FlateDecode") {
		if remainingBudget != nil && *remainingBudget <= 0 {
			return nil, false
		}
		limit := MaxPDFDecompressedStreamBytes
		if remainingBudget != nil && *remainingBudget < limit {
			limit = *remainingBudget
		}
		zr, err := zlib.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, false
		}
		out, err := io.ReadAll(io.LimitReader(zr, limit))
		_ = zr.Close()
		if err != nil {
			return nil, false
		}
		if remainingBudget != nil {
			*remainingBudget -= int64(len(out))
		}
		return out, true
	}
	return raw, true
}

type pdfSpan struct {
	x        float64
	y        float64
	fontSize float64
	text     string
}

// ExtractPDFText extracts human-readable UTF-8 text from standard PDF files
// (with per-font ToUnicode CMaps, FlateDecode streams, and coordinate-aware line reconstruction)
// using only the Go standard library.
func ExtractPDFText(pdfBytes []byte) string {
	if len(pdfBytes) == 0 {
		return ""
	}
	// 1. Index all PDF objects by object number.
	objects := make(map[int][]byte)
	objOrder := make([]int, 0, 64)
	for _, m := range rePDFObject.FindAllSubmatch(pdfBytes, -1) {
		num, err := strconv.Atoi(string(m[1]))
		if err != nil {
			continue
		}
		objects[num] = m[2]
		objOrder = append(objOrder, num)
	}

	// 2. Parse all ToUnicode CMap objects by object number (enforcing total decompression budget).
	budget := MaxPDFTotalDecompressedBytes
	cmapsByObj := make(map[int]map[uint16]string)
	fallbackCMap := make(map[uint16]string)
	for _, num := range objOrder {
		dec, ok := decompressObjStream(objects[num], &budget)
		if !ok {
			continue
		}
		if bytes.Contains(dec, []byte("beginbfchar")) || bytes.Contains(dec, []byte("beginbfrange")) {
			cm := parseCMap(dec)
			if len(cm) > 0 {
				cmapsByObj[num] = cm
				for k, v := range cm {
					if _, exists := fallbackCMap[k]; !exists {
						fallbackCMap[k] = v
					}
				}
			}
		}
	}

	// 3. Map Font objects -> ToUnicode CMap, and Font resource names (/F1, /F2...) -> CMap.
	fontObjCMap := make(map[int]map[uint16]string)
	for _, num := range objOrder {
		body := string(objects[num])
		if m := reToUnicodeRef.FindStringSubmatch(body); len(m) >= 2 {
			if tuObj, err := strconv.Atoi(m[1]); err == nil {
				if cm, ok := cmapsByObj[tuObj]; ok {
					fontObjCMap[num] = cm
				}
			}
		}
	}
	// Resolve Type0 fonts pointing to DescendantFonts if needed.
	for _, num := range objOrder {
		if _, ok := fontObjCMap[num]; ok {
			continue
		}
		body := string(objects[num])
		if m := reDescendantRef.FindStringSubmatch(body); len(m) >= 2 {
			if dObj, err := strconv.Atoi(m[1]); err == nil {
				if cm, ok := fontObjCMap[dObj]; ok {
					fontObjCMap[num] = cm
				}
			}
		}
	}

	fontNameCMap := make(map[string]map[uint16]string)
	for _, num := range objOrder {
		body := string(objects[num])
		if !strings.Contains(body, "/Font") {
			continue
		}
		for _, m := range reFontRef.FindAllStringSubmatch(body, -1) {
			refObj, err := strconv.Atoi(m[2])
			if err != nil {
				continue
			}
			if cm, ok := fontObjCMap[refObj]; ok {
				fontNameCMap[m[1]] = cm
			}
		}
	}

	// 4. Extract positioned text phrases per BT...ET block on each page.
	var pagesOut []string
	for _, num := range objOrder {
		dec, ok := decompressObjStream(objects[num], &budget)
		if !ok || !bytes.Contains(dec, []byte("BT")) || (!bytes.Contains(dec, []byte("Tj")) && !bytes.Contains(dec, []byte("TJ"))) {
			continue
		}
		spans := make([]pdfSpan, 0, 128)
		curFont := ""
		curSize := PDFDefaultFontSize

		for _, bt := range reBTBlock.FindAllSubmatch(dec, -1) {
			block := string(bt[1])
			var lineSB strings.Builder
			spanX := 0.0
			spanY := 0.0
			curX := 0.0
			curY := 0.0
			yScale := 1.0
			hasText := false

			flush := func() {
				if s := strings.TrimSpace(lineSB.String()); s != "" {
					spans = append(spans, pdfSpan{x: spanX, y: spanY, fontSize: curSize, text: s})
				}
				lineSB.Reset()
				hasText = false
			}

			for _, tok := range reTextToken.FindAllStringSubmatch(block, -1) {
				full := tok[0]
				switch {
				case tok[1] != "": // /Font size Tf
					curFont = tok[1]
					if sz, err := strconv.ParseFloat(tok[2], 64); err == nil && sz > 0 {
						curSize = sz
					}
				case tok[7] != "" && tok[8] != "": // a b c d x y Tm
					if d, err := strconv.ParseFloat(tok[6], 64); err == nil && d != 0 {
						yScale = d
					}
					nx, _ := strconv.ParseFloat(tok[7], 64)
					ny, _ := strconv.ParseFloat(tok[8], 64)
					if hasText && math.Abs(ny-curY) > PDFSameLineYDelta {
						flush()
					}
					curX = nx
					curY = ny
					if !hasText {
						spanX, spanY = curX, curY
					}
				case tok[9] != "" && tok[10] != "": // dx dy Td/TD
					dx, _ := strconv.ParseFloat(tok[9], 64)
					dy, _ := strconv.ParseFloat(tok[10], 64)
					effDy := dy * yScale
					if hasText && math.Abs(effDy) > PDFSameLineYDelta {
						flush()
					}
					curX += dx
					curY += effDy
					if !hasText {
						spanX, spanY = curX, curY
					}
				case full == "T*":
					if hasText {
						flush()
					}
					curY -= curSize * 1.2 * yScale
				case tok[11] != "": // [...] TJ
					cm := fontNameCMap[curFont]
					if cm == nil {
						cm = fallbackCMap
					}
					for _, p := range reTJPart.FindAllStringSubmatch(tok[11], -1) {
						if p[1] != "" {
							lineSB.WriteString(decodePDFHexText(p[1], cm))
							hasText = true
						} else if p[2] != "" {
							lineSB.WriteString(decodePDFLiteral(p[2]))
							hasText = true
						} else if p[3] != "" {
							if kern, err := strconv.ParseFloat(p[3], 64); err == nil && kern < PDFKernSpaceThreshold {
								lineSB.WriteByte(' ')
							}
						}
					}
				case tok[12] != "": // <hex> Tj
					cm := fontNameCMap[curFont]
					if cm == nil {
						cm = fallbackCMap
					}
					if s := decodePDFHexText(tok[12], cm); s != "" {
						lineSB.WriteString(s)
						hasText = true
					}
				case tok[13] != "": // (lit) Tj
					if s := decodePDFLiteral(tok[13]); s != "" {
						lineSB.WriteString(s)
						hasText = true
					}
				}
			}
			if hasText {
				flush()
			}
		}

		if len(spans) == 0 {
			continue
		}
		// Detect whether coordinates are top-down (Qt/wkhtmltopdf with negative yScale -> positive increasing Y)
		// or standard PDF bottom-up (decreasing Y). We sort by reading order and group into rows.
		minY, maxY := spans[0].y, spans[0].y
		for _, sp := range spans[1:] {
			if sp.y < minY {
				minY = sp.y
			}
			if sp.y > maxY {
				maxY = sp.y
			}
		}
		if maxY-minY > 1 {
			// Check first span vs last span Y trend to preserve natural top-to-bottom order.
			topDown := spans[len(spans)-1].y > spans[0].y
			sort.SliceStable(spans, func(i, j int) bool {
				if math.Abs(spans[i].y-spans[j].y) > PDFRowGroupYDelta {
					if topDown {
						return spans[i].y < spans[j].y
					}
					return spans[i].y > spans[j].y
				}
				return spans[i].x < spans[j].x
			})
			var pageSB strings.Builder
			rowY := spans[0].y
			for idx, sp := range spans {
				if idx == 0 {
					pageSB.WriteString(sp.text)
					continue
				}
				if math.Abs(sp.y-rowY) > PDFRowGroupYDelta {
					pageSB.WriteByte('\n')
					rowY = sp.y
				} else {
					pageSB.WriteByte(' ')
				}
				pageSB.WriteString(sp.text)
			}
			pagesOut = append(pagesOut, pageSB.String())
		} else {
			var pageSB strings.Builder
			for _, sp := range spans {
				pageSB.WriteString(sp.text)
				pageSB.WriteByte('\n')
			}
			pagesOut = append(pagesOut, pageSB.String())
		}
	}

	rawAll := strings.Join(pagesOut, "\n\n")
	lines := strings.Split(rawAll, "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		l := strings.TrimSpace(reMultiSpace.ReplaceAllString(strings.ReplaceAll(line, "\u00a0", " "), " "))
		if l != "" {
			cleaned = append(cleaned, l)
		}
	}
	return reMultiNewline.ReplaceAllString(strings.Join(cleaned, "\n"), "\n\n")
}

func cleanMoneyString(raw string) (string, bool) {
	s := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(raw), " ", ""), "\u00a0", "")
	s = strings.ReplaceAll(s, ",", ".")
	m, err := NormalizeMoney(s)
	if err != nil {
		return "", false
	}
	return m, true
}

func normalizeDMYToISO(d, m, y string) string {
	if len(y) == 2 {
		y = "20" + y
	}
	return fmt.Sprintf("%s-%s-%s", y, m, d)
}

var ruMonthLower = map[string]string{
	"январ": "01", "феврал": "02", "март": "03", "апрел": "04",
	"май": "05", "мая": "05", "июн": "06", "июл": "07",
	"август": "08", "сентябр": "09", "октябр": "10", "ноябр": "11", "декабр": "12",
}

func detectPeriodFromText(text, fileName, fallback string) string {
	lower := strings.ToLower(text)
	for _, m := range reMonthYear.FindAllStringSubmatch(lower, -1) {
		for stem, mm := range ruMonthLower {
			if strings.HasPrefix(m[1], stem) {
				return m[2] + "-" + mm
			}
		}
	}
	if m := reDateRange.FindStringSubmatch(text); len(m) == 7 {
		yr := m[6]
		if len(yr) == 2 {
			yr = "20" + yr
		}
		return yr + "-" + m[5]
	}
	if m := reDateISOInName.FindStringSubmatch(fileName); len(m) >= 3 {
		return m[1] + "-" + m[2]
	}
	if fallback != "" {
		return fallback
	}
	return BishkekPeriod(Now())
}

var (
	reAccPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)(?:лицевой\s+сч[её]т|л/с|код\s+плательщика|№\s*сч[её]та|сч[её]т\s*№|единый\s+код|эсеп\s+номери)\s*[:№#-]?\s*([0-9][0-9-]{3,20})`),
		regexp.MustCompile(`(?i)\bл\.?\s*с\.?\s*[:№#-]?\s*([0-9][0-9-]{3,20})`),
		regexp.MustCompile(`(?i)код\s*[:№#-]?\s*([0-9]{4,14})`),
	}
	reTotalPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)(?:бардыгы\s*/\s*итого\s+к\s+оплате|бардык\s+төлөм\s*/\s*итого\s+к\s+оплате|итого\s+к\s+оплате|всего\s+к\s+оплате|сумма\s+к\s+оплате|к\s+оплате\s+за\s+эл\.эн\.|к\s+оплате)\s*[:\-]?\s*(\d{1,3}(?:[\s\x{00a0}]\d{3})*[.,]\d{2}|\d+[.,]\d{2})`),
		regexp.MustCompile(`(?i)\bитого\b[^\n\d]{0,24}(\d{1,3}(?:[\s\x{00a0}]\d{3})*[.,]\d{2}|\d+[.,]\d{2})`),
	}
	reDuePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)(?:срок\s+оплаты|оплатить\s+до|оплата\s+до)\s*[:\-]?\s*(?:до\s+)?(\d{2})\.(\d{2})\.(\d{2,4})`),
	}
)

type serviceLineRule struct {
	id   string
	name string
	re   *regexp.Regexp
}

var mydomLineRules = []serviceLineRule{
	{id: "item_heat", name: "МП «Бишкектеплосеть» — Отопление и ГВС", re: regexp.MustCompile(`(?i)(?:теплосет|отоплен|горяч\w*\s+вод|гвс)`)},
	{id: "item_water", name: "ПЭУ «Бишкекводоканал» — Холодная вода и стоки", re: regexp.MustCompile(`(?i)(?:водоканал|холодн\w*\s+вод|хвс|водоснабж|водоотвед|канализац|\bсуу\b)`)},
	{id: "item_trash", name: "МП «Тазалык» — Вывоз ТБО", re: regexp.MustCompile(`(?i)(?:тазалык|вывоз\s+тбо|мусор)`)},
	{id: "item_lift", name: "Бишкекгорлифт / Лифт", re: regexp.MustCompile(`(?i)(?:горлифт|\bлифт\b)`)},
	{id: "item_hoa", name: "Содержание дома и ТСЖ", re: regexp.MustCompile(`(?i)(?:\bтсж\b|содержан\w*\s+дом|техобслужив|домофон)`)},
	{id: "item_gas", name: "ОсОО «Газпром Кыргызстан» — Природный газ", re: regexp.MustCompile(`(?i)(?:газпром|природн\w*\s+газ)`)},
	{id: "item_elec", name: "ОАО «НЭСК» — Электроэнергия", re: regexp.MustCompile(`(?i)(?:нэск|электроэнерг|энергосбыт)`)},
	{id: "item_isp", name: "Интернет и ТВ", re: regexp.MustCompile(`(?i)(?:homeline|хоумлайн|aknet|акнет|megaline|saima|интернет)`)},
}

// ParseUtilityReceiptBundle splits a multi-section Moy Dom PDF (e.g. Page 1 Unified Municipal
// Receipt + Page 2 OJSC NESK Electricity) into individual ParsedPDFReceipt entries.
func ParseUtilityReceiptBundle(pdfBytes []byte, fileName, fallbackPeriod string) []ParsedPDFReceipt {
	text := ExtractPDFText(pdfBytes)
	return ParseUtilityReceiptBundleText(text, fileName, fallbackPeriod)
}

var reNeskSectionSplit = regexp.MustCompile(`(?i)ОАО\s*["«]?НЭСК["»]?`)

func ParseUtilityReceiptBundleText(text, fileName, fallbackPeriod string) []ParsedPDFReceipt {
	lower := strings.ToLower(text)
	hasUnified := strings.Contains(lower, "единая квитанция") || strings.Contains(lower, "бирдиктүү")
	neskLoc := reNeskSectionSplit.FindStringIndex(text)

	if hasUnified && neskLoc != nil && neskLoc[0] > 200 {
		mydomPart := strings.TrimSpace(text[:neskLoc[0]])
		neskPart := strings.TrimSpace(text[neskLoc[0]:])
		// Prefer filename period for combined PDFs since page 1 often lists previous billing period.
		effFallback := fallbackPeriod
		if m := reDateISOInName.FindStringSubmatch(fileName); len(m) >= 3 {
			effFallback = m[1] + "-" + m[2]
		}
		first := ParseUtilityReceiptText(mydomPart, fileName, effFallback)
		second := ParseUtilityReceiptText(neskPart, fileName, effFallback)
		if effFallback != "" {
			first.Period = effFallback
			second.Period = effFallback
			if len(effFallback) == 7 {
				first.DueDate = effFallback + "-25"
				second.DueDate = effFallback + "-30"
			}
		}
		out := []ParsedPDFReceipt{first}
		if second.Amount != "0.00" || len(second.Items) > 0 {
			out = append(out, second)
		}
		return out
	}
	return []ParsedPDFReceipt{ParseUtilityReceiptText(text, fileName, fallbackPeriod)}
}

// ParseUtilityReceiptPDF extracts structured receipt fields from a Bishkek utility PDF
// (Мой дом, ОАО НЭСК / Мой свет, Бишкектеплосеть, Газпром, Водоканал, ISP).
func ParseUtilityReceiptPDF(pdfBytes []byte, fileName, fallbackPeriod string) ParsedPDFReceipt {
	text := ExtractPDFText(pdfBytes)
	return ParseUtilityReceiptText(text, fileName, fallbackPeriod)
}

// ParseUtilityReceiptText parses extracted receipt text (exposed for clean unit testing).
func ParseUtilityReceiptText(text, fileName, fallbackPeriod string) ParsedPDFReceipt {
	lower := strings.ToLower(text)

	// 1. Detect category & default title
	category := "mydom"
	title := "Единая квитанция · Мэрия г. Бишкек"
	isUnified := strings.Contains(lower, "единая квитанция") ||
		strings.Contains(lower, "бирдиктүү") ||
		strings.Contains(lower, "мой дом") ||
		strings.Contains(lower, "тазалык")
	switch {
	case isUnified:
		category = "mydom"
		title = "Единая квитанция · Мэрия г. Бишкек"
	case strings.Contains(lower, "нэск") || strings.Contains(lower, "электроэнерг") || strings.Contains(lower, "энергосбыт") || strings.Contains(lower, "квт"):
		category = "electricity"
		title = "ОАО «НЭСК» · Счёт за электроэнергию"
	case strings.Contains(lower, "теплосет") || strings.Contains(lower, "гкал"):
		category = "heat"
		title = "Бишкектеплосеть · Отопление и ГВС"
	case strings.Contains(lower, "газпром"):
		category = "gas"
		title = "Газпром Кыргызстан · Природный газ"
	case strings.Contains(lower, "водоканал"):
		category = "water"
		title = "Бишкекводоканал · Вода и стоки"
	case strings.Contains(lower, "homeline") || strings.Contains(lower, "хоумлайн") || strings.Contains(lower, "интернет"):
		category = "internet"
		title = "Квитанция за интернет"
	}

	// 2. Account number
	account := ""
	for _, re := range reAccPatterns {
		if m := re.FindStringSubmatch(text); len(m) >= 2 {
			account = strings.TrimSpace(m[1])
			break
		}
	}

	// 3. Period
	period := detectPeriodFromText(text, fileName, fallbackPeriod)

	// 4. Due date
	dueDate := ""
	for _, re := range reDuePatterns {
		if m := re.FindStringSubmatch(text); len(m) == 4 {
			dueDate = normalizeDMYToISO(m[1], m[2], m[3])
			break
		}
	}
	if dueDate == "" && len(period) == 7 {
		if category == "electricity" {
			dueDate = period + "-30"
		} else {
			dueDate = period + "-25"
		}
	}

	// 5. Total amount
	amount := "0.00"
	foundTotal := false
	for _, re := range reTotalPatterns {
		matches := re.FindAllStringSubmatch(text, -1)
		if len(matches) > 0 {
			last := matches[len(matches)-1]
			if norm, ok := cleanMoneyString(last[1]); ok && norm != "0.00" {
				amount = norm
				foundTotal = true
				break
			}
		}
	}

	// 6. Line items
	items := make([]ReceiptItem, 0)
	if category == "electricity" {
		vol := ""
		if km := reKwhVal.FindStringSubmatch(text); len(km) >= 2 {
			vol = strings.ReplaceAll(km[1], ",", ".")
		}
		if amount != "0.00" || vol != "" {
			items = append(items, ReceiptItem{
				ID:     "elec_pdf_1",
				Name:   "Электроэнергия ОАО «НЭСК»",
				Amount: amount,
				Unit:   "кВт·ч",
				Volume: vol,
			})
		}
	} else {
		seen := make(map[string]bool)
		for _, line := range strings.Split(text, "\n") {
			for _, rule := range mydomLineRules {
				if seen[rule.id] || !rule.re.MatchString(line) {
					continue
				}
				moneyMatches := reMoneyVal.FindAllStringSubmatch(line, -1)
				if len(moneyMatches) == 0 {
					continue
				}
				lastMoney := moneyMatches[len(moneyMatches)-1][1]
				if norm, ok := cleanMoneyString(lastMoney); ok && norm != "0.00" {
					seen[rule.id] = true
					items = append(items, ReceiptItem{
						ID:     rule.id,
						Name:   rule.name,
						Amount: norm,
					})
				}
			}
		}
	}

	// If no explicit total found, sum extracted line items.
	if !foundTotal && len(items) > 0 {
		var sum float64
		for _, it := range items {
			f, _ := strconv.ParseFloat(it.Amount, 64)
			sum += f
		}
		if sum > 0 {
			amount = fmt.Sprintf("%.2f", sum)
			foundTotal = true
		}
	}
	if len(items) == 0 && amount != "0.00" {
		items = append(items, ReceiptItem{
			ID:     "pdf_item_1",
			Name:   title,
			Amount: amount,
		})
	}

	confidence := "low"
	if foundTotal && account != "" {
		confidence = "high"
	} else if foundTotal || account != "" {
		confidence = "medium"
	}

	notes := "Импортировано из PDF-квитанции"
	if fileName != "" {
		notes += " (" + fileName + ")"
	}
	if category == "electricity" && len(items) > 0 && items[0].Volume != "" {
		notes += fmt.Sprintf(" · расход %s кВт·ч", items[0].Volume)
	}
	notes += "."

	preview := text
	if len([]rune(preview)) > MaxPDFPreviewRunes {
		preview = string([]rune(preview)[:MaxPDFPreviewRunes]) + "…"
	}

	return ParsedPDFReceipt{
		Category:   category,
		Title:      title,
		Account:    account,
		Period:     period,
		Amount:     amount,
		DueDate:    dueDate,
		Items:      items,
		Notes:      notes,
		Confidence: confidence,
		RawPreview: preview,
	}
}
