package main

import (
	"fmt"
	"os"
	"strings"
)

const WAYPOINTS = "roygbv"

func main() {
	input := load_input()

	// Part Two
	//rearrange_input(&input)
	rearrange_input_new(&input)
	//fmt.Printf("Rearrange new input %s\n", input)

	// Part One
	robot_distance := robot_program(input)
	fmt.Printf("Robot total distance %d\n", robot_distance)
}

// Second attempt with more simplay way. Just adding the num of time a waypoint is repeted and then calculate where should it be on the program (input)
func rearrange_input_new(input *string) {

	var waypoints_count []int = make([]int, len(WAYPOINTS))

	for _, step := range *input {
		waypoint_index := strings.IndexRune(WAYPOINTS, step)

		if waypoint_index == 0 {
			waypoint_index = len(WAYPOINTS)
		}

		waypoints_count_index := len(WAYPOINTS) - waypoint_index

		waypoints_count[waypoints_count_index]++
	}

	*input = ""
	for i, v := range waypoints_count {
		waypoint := ""
		if i == 0 {
			waypoint = string(WAYPOINTS[0])
		} else {
			waypoint = string(WAYPOINTS[len(WAYPOINTS)-i])
		}

		for range v {
			*input += waypoint
		}
	}
}

// First attempt to arrange input with array management
func rearrange_input(input *string) {

	var arrange_input []rune = make([]rune, len(*input))

	for _, next_step := range *input {
		next_pos_index := strings.IndexRune(WAYPOINTS, next_step)

		if next_pos_index == 0 {
			next_pos_index = len(WAYPOINTS)
		}

		new_arrage_input_index := len(WAYPOINTS) - next_pos_index

		for arrange_input[new_arrage_input_index] != 0 {
			if arrange_input[new_arrage_input_index] != next_step && arrange_input[new_arrage_input_index-1] == next_step {
				for i := len(arrange_input) - 1; i > new_arrage_input_index; i-- {
					curr_append_val := arrange_input[i-1]

					arrange_input[i-1] = 0
					arrange_input[i] = curr_append_val
				}
				break
			}
			new_arrage_input_index++
		}

		arrange_input[new_arrage_input_index] = next_step
	}
	*input = string(arrange_input)
}

// Part One: Robot program, steps of robot
func robot_program(input string) (robot_distance int) {
	robot_last_waypoint_pos := 0
	for _, next_step := range input {
		next_pos_index := strings.IndexRune(WAYPOINTS, next_step)
		next_pos_offset := next_pos_index - robot_last_waypoint_pos

		// Si es menor o igual a 0 significa que la siguiente iteración es pasada un bucle completo de waypoins
		// Se le suma a la los pasos en este bucle de waypoints los que me sobraban en al anterior (len(waypoints) - robot_last_waypoint_pos)
		if next_pos_offset <= 0 {
			next_pos_offset = (len(WAYPOINTS) - robot_last_waypoint_pos) + next_pos_index
		}

		robot_distance += next_pos_offset
		robot_last_waypoint_pos = next_pos_index // Guardamos la posicion del w

	}
	return
}

func load_input() string {
	data, err := os.ReadFile("input.txt")

	if err != nil {
		panic(err)
	}

	text := string(data)

	return strings.Trim(text, "\n")
}
