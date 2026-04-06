package link

import (
	"fmt"

	"github.com/muhinfa/link-shortener/pkg/db"
	"gorm.io/gorm/clause"
)

type linkRepository struct {
	database *db.Db
}

func NewLinkRepository(database *db.Db) *linkRepository {
	return &linkRepository{
		database: database,
	}
}

func (r *linkRepository) Create(link *Link) (*Link, error) {
	result := r.database.Create(link)
	if result.Error != nil {
		return nil, fmt.Errorf("link.Repository.Create failed to create link: %w", result.Error)
	}
	return link, nil
}

func (r *linkRepository) GetByHash(hash string) (*Link, error) {
	var link Link
	result := r.database.First(&link, "hash = ?", hash)
	if result.Error != nil {
		return nil, fmt.Errorf("link.Repository.GetByHash failed to get link by hash: %w", result.Error)
	}
	return &link, nil
}

func (r *linkRepository) Update(link *Link) (*Link, error) {
	result := r.database.Clauses(clause.Returning{}).Updates(link)
	if result.Error != nil {
		return nil, fmt.Errorf("link.Repository.Update failed to update link: %w", result.Error)
	}
	return link, nil
}

func (r *linkRepository) Delete(id uint64) error {
	result := r.database.Delete(&Link{}, id)
	if result.Error != nil {
		return fmt.Errorf("link.Repository.Delete failed to delete link: %w", result.Error)
	}
	return nil
}

func (r *linkRepository) GetByID(id uint64) (*Link, error) {
	var link Link
	result := r.database.First(&link, id)
	if result.Error != nil {
		return nil, fmt.Errorf("link.Repository.GetByID failed to get link by ID: %w", result.Error)
	}
	return &link, nil
}

func (r *linkRepository) Count() int64 {
	var count int64
	r.database.
		Table("links").
		Where("deleted_at is null").
		Count(&count)
	return count
}

func (r *linkRepository) GetAll(limit, offset int) []Link {
	var links []Link
	r.database.
		Table("links").
		Where("deleted_at is null").
		Order("id asc").
		Limit(limit).
		Offset(offset).
		Scan(&links)
	return links
}
