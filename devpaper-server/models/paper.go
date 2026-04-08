package models

import "gorm.io/datatypes"

type Paper struct {
	BaseModel

	ArxivID  string `gorm:"unique"`
	Title    string
	Abstract string
	Authors  datatypes.JSON
	PDFUrl   string

	Chunks []Chunk `gorm:"foreignKey:PaperID;references:ID"`
}
