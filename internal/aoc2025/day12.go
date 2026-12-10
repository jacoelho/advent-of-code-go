package aoc2025

import (
	"cmp"
	"fmt"
	"io"
	"math/bits"
	"slices"
	"strconv"
	"strings"

	"github.com/jacoelho/advent-of-code-go/pkg/convert"
	"github.com/jacoelho/advent-of-code-go/pkg/grid"
)

const maxGiftShapes = 16

type giftOrientation struct {
	cells         []grid.Position2D[int]
	width, height int
}

type giftShape struct {
	orientations []giftOrientation
}

type giftRegion struct {
	width, height int
	counts        []int
}

func giftOrientations(cells []grid.Position2D[int]) []giftOrientation {
	seen := make(map[string]bool)
	var orientations []giftOrientation
	for reflection := range 2 {
		for rotations := range 4 {
			variant := make([]grid.Position2D[int], len(cells))
			minX, minY := 32, 32
			for i, cell := range cells {
				if reflection == 1 {
					cell.X = -cell.X
				}
				for range rotations {
					cell = cell.TurnRight()
				}
				variant[i] = cell
				minX, minY = min(minX, cell.X), min(minY, cell.Y)
			}
			width, height := 0, 0
			for i := range variant {
				variant[i].X -= minX
				variant[i].Y -= minY
				width, height = max(width, variant[i].X+1), max(height, variant[i].Y+1)
			}
			slices.SortFunc(variant, func(a, b grid.Position2D[int]) int {
				return cmp.Or(cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X))
			})
			key := make([]byte, 0, 2*len(variant))
			for _, cell := range variant {
				key = append(key, byte(cell.X), byte(cell.Y))
			}
			if !seen[string(key)] {
				seen[string(key)] = true
				orientations = append(orientations, giftOrientation{cells: variant, width: width, height: height})
			}
		}
	}
	return orientations
}

func parseGiftSummary(r io.Reader) ([]giftShape, []giftRegion, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, nil, err
	}
	input := strings.TrimSpace(strings.ReplaceAll(string(data), "\r\n", "\n"))
	sections := strings.Split(input, "\n\n")
	if len(sections) < 2 || len(sections)-1 > maxGiftShapes {
		return nil, nil, fmt.Errorf("gift summary needs 1 to %d shapes and regions", maxGiftShapes)
	}
	shapes := make([]giftShape, len(sections)-1)
	for _, section := range sections[:len(sections)-1] {
		id, cells, err := parseGiftShape(section)
		if err != nil {
			return nil, nil, err
		}
		if id < 0 || id >= len(shapes) || shapes[id].orientations != nil {
			return nil, nil, fmt.Errorf("gift shape indices must be unique and contiguous from zero")
		}
		shapes[id] = giftShape{orientations: giftOrientations(cells)}
	}
	var regions []giftRegion
	for line := range strings.SplitSeq(sections[len(sections)-1], "\n") {
		region, err := parseGiftRegion(line, len(shapes))
		if err != nil {
			return nil, nil, err
		}
		regions = append(regions, region)
	}
	return shapes, regions, nil
}

func parseGiftShape(section string) (int, []grid.Position2D[int], error) {
	lines := strings.Split(section, "\n")
	idText, ok := strings.CutSuffix(lines[0], ":")
	if !ok || len(lines) < 2 || len(lines)-1 > 32 {
		return 0, nil, fmt.Errorf("gift shape needs an index and 1 to 32 rows")
	}
	id, err := convert.ScanNumber[int]([]byte(idText))
	if err != nil {
		return 0, nil, fmt.Errorf("gift shape index: %w", err)
	}
	width := len(lines[1])
	if width == 0 || width > 32 {
		return 0, nil, fmt.Errorf("gift shape width must be 1 to 32")
	}
	var cells []grid.Position2D[int]
	for y, line := range lines[1:] {
		if len(line) != width {
			return 0, nil, fmt.Errorf("gift shape %d has inconsistent row width", id)
		}
		for x, cell := range line {
			switch cell {
			case '#':
				cells = append(cells, grid.NewPosition2D(x, y))
			case '.':
			default:
				return 0, nil, fmt.Errorf("invalid gift shape tile %q", cell)
			}
		}
	}
	if len(cells) == 0 {
		return 0, nil, fmt.Errorf("gift shape %d is empty", id)
	}
	return id, cells, nil
}

func parseGiftRegion(line string, shapeCount int) (giftRegion, error) {
	var region giftRegion
	dimensions, counts, ok := strings.Cut(line, ":")
	if !ok {
		return region, fmt.Errorf("gift region needs dimensions and counts")
	}
	widthText, heightText, ok := strings.Cut(dimensions, "x")
	if !ok {
		return region, fmt.Errorf("gift region needs width x height")
	}
	width, err := parseGiftDimension(widthText)
	if err != nil {
		return region, fmt.Errorf("gift region width: %w", err)
	}
	height, err := parseGiftDimension(heightText)
	if err != nil {
		return region, fmt.Errorf("gift region height: %w", err)
	}
	region = giftRegion{width: width, height: height}
	for field := range strings.FieldsSeq(counts) {
		count, err := convert.ScanNumber[int]([]byte(field))
		if err != nil {
			return region, fmt.Errorf("gift count: %w", err)
		}
		if count < 0 {
			return region, fmt.Errorf("gift count must not be negative")
		}
		region.counts = append(region.counts, count)
	}
	if len(region.counts) != shapeCount {
		return region, fmt.Errorf("gift region needs one count for each of %d shapes", shapeCount)
	}
	return region, nil
}

func parseGiftDimension(text string) (int, error) {
	value, err := convert.ScanNumber[int]([]byte(text))
	if err != nil {
		return 0, err
	}
	if value < 1 {
		return 0, fmt.Errorf("gift region dimension must be positive")
	}
	return value, nil
}

func giftsFitInBoxes(shapes []giftShape, region giftRegion, pieces int64) bool {
	for boxWidth := 1; boxWidth <= min(region.width, 32); boxWidth++ {
		boxHeight := 0
		for i, shape := range shapes {
			if region.counts[i] == 0 {
				continue
			}
			height := 33
			for _, orientation := range shape.orientations {
				if orientation.width <= boxWidth {
					height = min(height, orientation.height)
				}
			}
			boxHeight = max(boxHeight, height)
		}
		if boxHeight <= 32 && int64(region.width/boxWidth)*int64(region.height/boxHeight) >= pieces {
			return true
		}
	}
	return false
}

type giftPackingState struct {
	occupied uint64
	counts   [maxGiftShapes]uint8
}

func packGiftRegion(shapes []giftShape, region giftRegion) (bool, error) {
	pieces, ok := giftsFitByArea(shapes, region)
	if !ok {
		return false, nil
	}
	if pieces == 0 || giftsFitInBoxes(shapes, region, pieces) {
		return true, nil
	}
	if int64(region.width)*int64(region.height) > 64 {
		return false, fmt.Errorf("unsupported gift region: exact placement needs at most 64 cells")
	}
	packer := giftPacker{
		shapes:     shapes,
		placements: giftPlacements(shapes, region),
		failed:     make(map[giftPackingState]bool),
	}
	initial := giftPackingState{}
	for i, count := range region.counts {
		initial.counts[i] = uint8(count)
	}
	return packer.search(initial), nil
}

func giftsFitByArea(shapes []giftShape, region giftRegion) (int64, bool) {
	var area, pieces int64
	for i, count := range region.counts {
		if count == 0 {
			continue
		}
		pieces += int64(count)
		area += int64(count) * int64(len(shapes[i].orientations[0].cells))
		fits := false
		for _, orientation := range shapes[i].orientations {
			if orientation.width <= region.width && orientation.height <= region.height {
				fits = true
				break
			}
		}
		if !fits {
			return 0, false
		}
	}
	return pieces, area <= int64(region.width)*int64(region.height)
}

func giftPlacements(shapes []giftShape, region giftRegion) [][]uint64 {
	placements := make([][]uint64, len(shapes))
	for i, shape := range shapes {
		if region.counts[i] == 0 {
			continue
		}
		seen := make(map[uint64]bool)
		for _, orientation := range shape.orientations {
			for y := 0; y <= region.height-orientation.height; y++ {
				for x := 0; x <= region.width-orientation.width; x++ {
					var mask uint64
					for _, cell := range orientation.cells {
						mask |= uint64(1) << ((y+cell.Y)*region.width + x + cell.X)
					}
					if !seen[mask] {
						seen[mask] = true
						placements[i] = append(placements[i], mask)
					}
				}
			}
		}
	}
	return placements
}

type giftPacker struct {
	shapes     []giftShape
	placements [][]uint64
	failed     map[giftPackingState]bool
}

func (p *giftPacker) legalPlacements(shape int, occupied uint64) ([]uint64, uint64) {
	var legal []uint64
	var cells uint64
	for _, placement := range p.placements[shape] {
		if placement&occupied == 0 {
			legal = append(legal, placement)
			cells |= placement
		}
	}
	return legal, cells
}

func (p *giftPacker) reject(state giftPackingState) bool {
	p.failed[state] = true
	return false
}

func (p *giftPacker) search(state giftPackingState) bool {
	if p.failed[state] {
		return false
	}
	chosen := -1
	var choices []uint64
	var allCells uint64
	requiredArea := 0
	for i, count := range state.counts[:len(p.shapes)] {
		if count == 0 {
			continue
		}
		required := int(count) * len(p.shapes[i].orientations[0].cells)
		requiredArea += required
		legal, cells := p.legalPlacements(i, state.occupied)
		if len(legal) < int(count) || bits.OnesCount64(cells) < required {
			return p.reject(state)
		}
		allCells |= cells
		if chosen == -1 || len(legal) < len(choices) {
			chosen, choices = i, legal
		}
	}
	if chosen == -1 {
		return true
	}
	if bits.OnesCount64(allCells) < requiredArea {
		return p.reject(state)
	}
	for _, placement := range choices {
		next := state
		next.occupied |= placement
		next.counts[chosen]--
		if p.search(next) {
			return true
		}
	}
	return p.reject(state)
}

func day12p01(r io.Reader) (string, error) {
	shapes, regions, err := parseGiftSummary(r)
	if err != nil {
		return "", err
	}
	count := 0
	for i, region := range regions {
		fits, err := packGiftRegion(shapes, region)
		if err != nil {
			return "", fmt.Errorf("gift region %d: %w", i+1, err)
		}
		if fits {
			count++
		}
	}
	return strconv.Itoa(count), nil
}
