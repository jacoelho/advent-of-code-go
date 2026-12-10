package aoc2022

import (
	"cmp"
	"fmt"
	"io"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/convert"
	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
)

type distressPacket struct {
	number int64
	list   []distressPacket
	isList bool
}

func parsePackets(r io.Reader) ([]distressPacket, error) {
	blocks, err := scanner.ReadBlocks(r)
	if err != nil {
		return nil, err
	}
	if len(blocks) == 0 {
		return nil, fmt.Errorf("empty input")
	}
	var packets []distressPacket
	for _, lines := range blocks {
		if len(lines) != 2 {
			return nil, fmt.Errorf("expected packet pair")
		}
		for _, line := range lines {
			parser := packetParser{line: line}
			packet, err := parser.parse()
			if err != nil {
				return nil, err
			}
			if parser.at != len(line) || !packet.isList {
				return nil, fmt.Errorf("expected complete list packet")
			}
			packets = append(packets, packet)
		}
	}
	return packets, nil
}

type packetParser struct {
	line string
	at   int
}

func (p *packetParser) parse() (distressPacket, error) {
	if p.at >= len(p.line) {
		return distressPacket{}, fmt.Errorf("truncated packet %q", p.line)
	}
	if p.line[p.at] != '[' {
		return p.parseNumber()
	}
	result := distressPacket{isList: true}
	p.at++
	if p.at < len(p.line) && p.line[p.at] == ']' {
		p.at++
		return result, nil
	}
	for {
		child, err := p.parse()
		if err != nil {
			return distressPacket{}, err
		}
		result.list = append(result.list, child)
		if p.at >= len(p.line) {
			return distressPacket{}, fmt.Errorf("unclosed packet")
		}
		switch p.line[p.at] {
		case ']':
			p.at++
			return result, nil
		case ',':
			p.at++
		default:
			return distressPacket{}, fmt.Errorf("invalid packet delimiter")
		}
	}
}

func (p *packetParser) parseNumber() (distressPacket, error) {
	start := p.at
	for p.at < len(p.line) && p.line[p.at] >= '0' && p.line[p.at] <= '9' {
		p.at++
	}
	value, err := convert.ScanNumber[int64]([]byte(p.line[start:p.at]))
	return distressPacket{number: value}, err
}

func comparePackets(a, b distressPacket) int {
	if !a.isList && !b.isList {
		return cmp.Compare(a.number, b.number)
	}
	left, right := a.list, b.list
	if !a.isList {
		left = []distressPacket{a}
	}
	if !b.isList {
		right = []distressPacket{b}
	}
	for i := range min(len(left), len(right)) {
		if order := comparePackets(left[i], right[i]); order != 0 {
			return order
		}
	}
	return cmp.Compare(len(left), len(right))
}

func day13p01(r io.Reader) (string, error) {
	packets, err := parsePackets(r)
	if err != nil {
		return "", err
	}
	total := 0
	for i := 0; i < len(packets); i += 2 {
		if comparePackets(packets[i], packets[i+1]) < 0 {
			total += i/2 + 1
		}
	}
	return strconv.Itoa(total), nil
}

func day13p02(r io.Reader) (string, error) {
	packets, err := parsePackets(r)
	if err != nil {
		return "", err
	}
	first, second := 1, 2
	// Inserted dividers follow existing equal packets in stable order.
	for _, packet := range packets {
		if comparePackets(packet, distressPacket{number: 2}) <= 0 {
			first++
		}
		if comparePackets(packet, distressPacket{number: 6}) <= 0 {
			second++
		}
	}
	return strconv.Itoa(first * second), nil
}
