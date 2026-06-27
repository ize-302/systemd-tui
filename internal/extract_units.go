// Package internal
package internal

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/ize-302/systemd-tui/enums"
)

func ExtractUnits(tmpFile *os.File) ([]enums.Unit, error) {
	file, err := os.Open(tmpFile.Name())
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var units []enums.Unit

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		text := scanner.Text()
		fields := strings.Fields(text)

		// I use .service to tell if line represents a service
		if strings.Contains(text, ".service") {
			var unit enums.Unit

			if fields[0] == "●" {
				unit.Name = fields[1]
				unit.Load = enums.LoadStatus(fields[2])
				unit.Active = enums.ActiveStatus(fields[3])
				unit.Sub = enums.SubStatus(fields[4])
				unit.Description = strings.Join(fields[5:], " ")
			} else {
				unit.Name = fields[0]
				unit.Load = enums.LoadStatus(fields[1])
				unit.Active = enums.ActiveStatus(fields[2])
				unit.Sub = enums.SubStatus(fields[3])
				unit.Description = strings.Join(fields[4:], " ")
			}

			units = append(units, unit)
			fmt.Println("unit: ", unit)
		}
	}
	return units, nil
}
