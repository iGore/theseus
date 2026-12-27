package npmgraph

import "unicode/utf16"

type balancedResult struct {
	start, end      int
	pre, body, post string
	unmatched       bool
}

func balancedMatch(open, close, input string) *balancedResult {
	start, end, ok := balancedRange(open, close, input)
	if !ok {
		return nil
	}
	units := utf16.Encode([]rune(input))
	openLen := len(utf16.Encode([]rune(open)))
	closeLen := len(utf16.Encode([]rune(close)))
	bodyStart := start + openLen
	if bodyStart > end {
		bodyStart = end
	}
	return &balancedResult{
		start: start, end: end,
		pre:  string(utf16.Decode(units[:start])),
		body: string(utf16.Decode(units[bodyStart:end])),
		post: string(utf16.Decode(units[end+closeLen:])),
	}
}

func indexUTF16(s, sub []uint16, from int) int {
	if from < 0 {
		from = 0
	}
	if from > len(s) {
		from = len(s)
	}
	for i := from; i+len(sub) <= len(s); i++ {
		j := 0
		for j < len(sub) && s[i+j] == sub[j] {
			j++
		}
		if j == len(sub) {
			return i
		}
	}
	return -1
}

func balancedRange(open, close, input string) (start, end int, ok bool) {
	s := utf16.Encode([]rune(input))
	a, b := utf16.Encode([]rune(open)), utf16.Encode([]rune(close))
	ai := indexUTF16(s, a, 0)
	bi := indexUTF16(s, b, ai+1)
	i := ai
	if ai >= 0 && bi > 0 {
		if open == close {
			return ai, bi, true
		}
		var begs []int
		left, right := len(s), 0
		for i >= 0 && !ok {
			if i == ai {
				begs = append(begs, i)
				ai = indexUTF16(s, a, i+1)
			} else if len(begs) == 1 {
				start, end, ok = begs[len(begs)-1], bi, true
				begs = begs[:len(begs)-1]
			} else {
				beg := begs[len(begs)-1]
				begs = begs[:len(begs)-1]
				if beg < left {
					left, right = beg, bi
				}
				bi = indexUTF16(s, b, i+1)
			}
			if ai < bi && ai >= 0 {
				i = ai
			} else {
				i = bi
			}
		}
		if len(begs) > 0 {
			return left, right, true
		}
	}
	return start, end, ok
}
