package utils

import (
	"log"
	"strconv"
	"time"
)

func ConvertEpochToHuman(convertEpoch string) string {
	epoch, err := strconv.ParseInt(convertEpoch, 10, 64)
	if err != nil {
		log.Fatal(err)
	}

	t := time.Unix(epoch, 0) //epoch
	return t.Local().UTC().Format("02-01-2006 15:04:05")

}

func NewEpoch(timeHuman string) int64 {
	t, err := time.Parse("02-01-2006 15:04:05", timeHuman)
	if err != nil {
		log.Fatal(err)
	}
	return t.Unix()
}
