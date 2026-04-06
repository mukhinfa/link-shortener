package link

import (
	"github.com/muhinfa/link-shortener/internal/stat"
	"github.com/muhinfa/link-shortener/pkg/utils"
	"gorm.io/gorm"
)

const hashLength = 16

type Link struct {
	gorm.Model
	URL   string      `json:"url"`
	Hash  string      `json:"hash" gorm:"uniqueIndex"`
	Stats []stat.Stat `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

func NewLink(url string) *Link {
	link := &Link{
		URL: url,
	}
	link.GenerateHash()

	return link
}

func (l *Link) GenerateHash() {
	l.Hash = utils.GenerateString(hashLength)
}
