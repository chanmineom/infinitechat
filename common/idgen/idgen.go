package idgen

import (
	"strconv"
	"time"

	"github.com/sony/sonyflake/v2"
)

var sf *sonyflake.Sonyflake

func init() {
	var err error
	sf, err = sonyflake.New(sonyflake.Settings{
		StartTime: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		MachineID: func() (int, error) {
			return 33, nil
		},
	})
	if err != nil {
		panic("idgen: " + err.Error())
	}
}

func Next() int64 {
	id, err := sf.NextID()
	if err != nil {
		panic("idgen: " + err.Error())
	}
	return id
}

func NextStr() string {
	id, err := sf.NextID()
	if err != nil {
		panic("idgen: " + err.Error())
	}
	return strconv.FormatInt(id, 10)
}
