package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	waypoints := "roygbv"
	robot_program := load_input()

	robot_distance := 0
	robot_last_waypoint_pos := 0
	for _, next_step := range robot_program {
		next_pos_index := strings.IndexRune(waypoints, next_step)
		next_pos_offset := next_pos_index - robot_last_waypoint_pos

		// Si es menor o igual a 0 significa que la siguiente iteración es pasada un bucle completo de waypoins
		// Se le suma a la los pasos en este bucle de waypoints los que me sobraban en al anterior (len(waypoints) - robot_last_waypoint_pos)
		if next_pos_offset <= 0 {
			next_pos_offset = (len(waypoints) - robot_last_waypoint_pos) + next_pos_index
		}

		robot_distance += next_pos_offset
		robot_last_waypoint_pos = next_pos_index // Guardamos la posicion del w

	}

	fmt.Printf("Robot total distance %d\n", robot_distance)
}

func load_input() string {
	data, err := os.ReadFile("input.txt")

	if err != nil {
		panic(err)
	}

	text := string(data)

	return strings.Trim(text, "\n")
}
