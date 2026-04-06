package link

import (
	"errors"
	"log"
)

type LinkRepository interface {
	Create(link *Link) (*Link, error)
	GetByHash(hash string) (*Link, error)
	Update(link *Link) (*Link, error)
	Delete(id uint64) error
	GetByID(id uint64) (*Link, error)
	GetAll(limit, offset int) []Link
	Count() int64
}

type UpdateLinkInput struct {
	ID   uint64
	URL  string
	Hash string
}

type LinkService struct {
	LinkRepository
}

func NewLinkService(linkRepository LinkRepository) *LinkService {
	return &LinkService{
		LinkRepository: linkRepository,
	}
}

func (s *LinkService) CreateLink(url string) (*Link, error) {
	var link *Link
	link = NewLink(url)
	for {
		existingLink, _ := s.GetByHash(link.Hash)
		if existingLink == nil {
			break
		}
		link.GenerateHash()
	}

	createdLink, err := s.Create(link)
	if err != nil {
		log.Printf("failed to create link: %v", err)
		return nil, err
	}

	return createdLink, nil
}

func (s *LinkService) GoToLink(hash string) (*Link, error) {
	link, err := s.GetByHash(hash)
	if err != nil {
		log.Printf("failed to get link by hash: %v", err)
		return nil, err
	}
	return link, nil
}

func (s *LinkService) UpdateLink(input UpdateLinkInput) (*Link, error) {

	link := &Link{
		URL:  input.URL,
		Hash: input.Hash,
	}
	link.ID = uint(input.ID)
	updatedLink, err := s.Update(link)
	if err != nil {
		log.Printf("failed to update link: %v", err)
		return nil, err
	}
	return updatedLink, nil
}

func (s *LinkService) DeleteLink(id uint64) error {
	_, err := s.GetByID(id)
	if err != nil {
		return errors.New(ErrNotFound)
	}
	if err = s.Delete(id); err != nil {
		log.Printf("failed to delete link: %v", err)
		return err
	}
	return nil
}

func (s *LinkService) GetLink(limit, offset int) ([]Link, error) {
	links, err := s.GetLink(limit, offset)
	if err != nil {
		log.Printf("failed to get links: %v", err)
		return nil, err
	}
	return links, nil
}

func (s *LinkService) Count() int64 {
	return s.Count()
}
