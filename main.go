package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type LoadStatus string

const (
	Loaded   LoadStatus = "loaded"
	NotFound LoadStatus = "not-found"
)

type ActiveStatus string

const (
	Active   ActiveStatus = "active"
	Inactive ActiveStatus = "inactive"
)

type SubStatus string

const (
	Running SubStatus = "running"
	Dead    SubStatus = "dead"
	Exited  SubStatus = "exited"
	Failed  SubStatus = "failed"
)

type Unit struct {
	Name        string
	Load        LoadStatus
	Active      ActiveStatus
	Sub         SubStatus
	Description string
}

func checkErr(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	cmdStruct := exec.Command("/bin/sh", "./script.sh")
	out, err := cmdStruct.Output()
	checkErr(err)

	tmpFile, err := os.CreateTemp("", "tmpFile")
	checkErr(err)
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write(out)
	checkErr(err)

	tmpDir, err := os.MkdirTemp("", "tmpDir")
	checkErr(err)

	defer os.RemoveAll(tmpDir)

	fname := filepath.Join(tmpDir, "file")
	err = os.WriteFile(fname, out, 0o666)
	checkErr(err)

	units, err := extractUnits(tmpFile)
	checkErr(err)

	fmt.Println("units count: ", len(units))
}

func extractUnits(tmpFile *os.File) ([]Unit, error) {
	file, err := os.Open(tmpFile.Name())
	checkErr(err)
	defer file.Close()

	var units []Unit

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		text := scanner.Text()
		fields := strings.Fields(text)

		// I use .service to tell if line represents a service
		if strings.Contains(text, ".service") {
			var unit Unit

			if fields[0] == "●" {
				unit.Name = fields[1]
				unit.Load = LoadStatus(fields[2])
				unit.Active = ActiveStatus(fields[3])
				unit.Sub = SubStatus(fields[4])
				unit.Description = strings.Join(fields[5:], " ")
			} else {
				unit.Name = fields[0]
				unit.Load = LoadStatus(fields[1])
				unit.Active = ActiveStatus(fields[2])
				unit.Sub = SubStatus(fields[3])
				unit.Description = strings.Join(fields[4:], " ")
			}

			units = append(units, unit)
			fmt.Println("unit: ", unit)
		}
	}
	return units, nil
}
