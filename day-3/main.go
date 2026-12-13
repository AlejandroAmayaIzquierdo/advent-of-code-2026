package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

const TREE_CHAR = '#' // 35

func main() {
	var input = &[][]rune{}
	load_input(input)

	squares := check_square_trees(input)
	fmt.Printf("Map contains %d squares of trees\n", squares)
}

type Vector2 struct {
	row int
	col int
}

func check_square_trees(input *[][]rune) (squares int) {
	squares_check := [][4]Vector2{}
	lenght := 1
	for lenght <= len(*input)-1 {
		for i := 0; i < len(*input)-1; i++ {
			for j := 0; j < len((*input)[0])-1; j++ {
				if (*input)[i][j] != TREE_CHAR {
					continue
				}

				for incli_row := 0; incli_row < lenght-1; incli_row++ {
					for incli_col := lenght; incli_col > 0; incli_col-- {
						edges := gen_rhomboid_edges(i, j, incli_row, incli_col)
						if check_shape(input, edges) && !check_square_already_in(squares_check, edges) {
							squares_check = append(squares_check, edges)
							squares++
						}
					}
				}
			}
		}
		lenght++
	}

	return
}

func gen_rhomboid_edges(i, j int, incli_row, incli_col int) (edges [4]Vector2) {
	// length := incli_col + incli_row
	for z := range edges {
		row := i
		col := j
		switch z {
		case 1:
			row += incli_row
			col += incli_col
		case 2:
			row = edges[1].row + incli_col
			col = edges[1].col - incli_row
		case 3:
			row += incli_col
			col -= incli_row
		}

		edges[z] = Vector2{row, col}
	}

	return
}

func check_shape(input *[][]rune, shape [4]Vector2) bool {
	num_of_points := 0
	for _, point := range shape {
		if point.row < 0 || point.col < 0 {
			continue
		}

		if point.row > len(*input)-1 || point.col > len((*input)[0])-1 {
			continue
		}

		if (*input)[point.row][point.col] == TREE_CHAR {
			num_of_points++
		}
	}

	return num_of_points == 4
}

func check_square_already_in(arr [][4]Vector2, input [4]Vector2) bool {
	for _, val := range arr {
		if val[0] == input[0] && val[1] == input[1] && val[2] == input[2] && val[3] == input[3] {
			return true
		}
	}
	return false
}

// Util
func load_input(input *[][]rune) {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewReader(file)

	for {
		line, err := scanner.ReadString('\n')

		if err == io.EOF {
			break
		}

		if err != nil {
			panic(err)
		}

		row := []rune{}
		for _, c := range line {
			if c == ' ' || c == '\n' {
				continue
			}
			row = append(row, c)
		}

		*input = append(*input, row)
	}
}
