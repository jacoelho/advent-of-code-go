package convert

import (
	"fmt"
	"reflect"
	"testing"
)

func TestToDigits(t *testing.T) {
	type testCase struct {
		input int
		want  []int
	}
	tests := []testCase{
		{
			input: 0,
			want:  []int{0},
		},
		{
			input: 1,
			want:  []int{1},
		},
		{
			input: 54321,
			want:  []int{5, 4, 3, 2, 1},
		},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d", tt.input), func(t *testing.T) {
			if got := ToDigits(tt.input); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ToDigits() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAppendDigitsKeepsPrefix(t *testing.T) {
	got := AppendDigits([]int{7}, "12-34,5")
	want := []int{7, 12, 34, 5}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("AppendDigits() = %v, want %v", got, want)
	}
}

func TestAppendDigitsReusesCapacity(t *testing.T) {
	buf := make([]int, 0, 4)
	line := []byte("1-2,3,4")
	allocs := testing.AllocsPerRun(100, func() {
		buf = AppendDigits(buf[:0], line)
	})
	if allocs != 0 {
		t.Errorf("AppendDigits allocated %v times with enough capacity, want 0", allocs)
	}
	if want := []int{1, 2, 3, 4}; !reflect.DeepEqual(buf, want) {
		t.Errorf("AppendDigits() = %v, want %v", buf, want)
	}
}

func TestExtractDigits(t *testing.T) {
	type testCase struct {
		input string
		want  []int
	}
	tests := []testCase{
		{
			input: "123 -456 78 -9abc-10,0 - 3",
			want:  []int{123, -456, 78, -9, -10, 0, 3},
		},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := ExtractDigits[int](tt.input); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExtractDigits() = %v, want %v", got, tt.want)
			}
			if got := ExtractDigits[int]([]byte(tt.input)); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExtractDigits([]byte) = %v, want %v", got, tt.want)
			}
		})
	}
}
