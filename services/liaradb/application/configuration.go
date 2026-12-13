package application

import (
	"os"

	"github.com/cardboardrobots/config"
)

type configuration struct {
	Port           int    `yaml:"port" config:"PORT"`
	Buffers        int    `yaml:"buffers" config:"BUFFERS"`
	BlockSize      int    `yaml:"blockSize" config:"BLOCK_SIZE"`
	RecordSize     int    `yaml:"recordSize" config:"RECORD_SIZE"`
	WriteQueueSize int    `yaml:"writeQueueSize" config:"WRITE_QUEUE_SIZE"`
	Directory      string `yaml:"directory" config:"DIRECTORY"`
}

func LoadConfig(dir string) (configuration, error) {
	return config.ReadConfigFile[configuration](os.DirFS(dir), "config.yml")
}
