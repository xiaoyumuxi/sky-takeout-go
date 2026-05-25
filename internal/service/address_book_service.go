package service

import (
	"errors"
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/model"
	"sky-takeout-go/internal/repository"
	"strings"
)

type AddressBookService struct {
	addressBookRepository *repository.AddressBookRepository
}

func NewAddressBookService(addressBookRepository *repository.AddressBookRepository) *AddressBookService {
	return &AddressBookService{
		addressBookRepository: addressBookRepository,
	}
}

func (s *AddressBookService) Save(req dto.AddressBookDTO, userID int64) error {
	address, err := buildAddressBook(req, userID)
	if err != nil {
		return err
	}

	if address.IsDefault == 1 {
		if err := s.addressBookRepository.Save(address); err != nil {
			return errors.New("新增地址失败")
		}
		return s.addressBookRepository.SetDefault(address.ID, userID)
	}

	if err := s.addressBookRepository.Save(address); err != nil {
		return errors.New("新增地址失败")
	}

	return nil
}

func (s *AddressBookService) List(userID int64) ([]model.AddressBook, error) {
	addresses, err := s.addressBookRepository.ListByUserID(userID)
	if err != nil {
		return nil, err
	}
	for i := range addresses {
		addresses[i].Sex = normalizeAddressSexForClient(addresses[i].Sex)
	}
	return addresses, nil
}

func (s *AddressBookService) GetByID(id int64, userID int64) (*model.AddressBook, error) {
	address, err := s.addressBookRepository.FindByIDAndUserID(id, userID)
	if err != nil {
		return nil, err
	}
	address.Sex = normalizeAddressSexForClient(address.Sex)
	return address, nil
}

func (s *AddressBookService) GetDefault(userID int64) (*model.AddressBook, error) {
	address, err := s.addressBookRepository.FindDefaultByUserID(userID)
	if err != nil {
		return nil, err
	}
	address.Sex = normalizeAddressSexForClient(address.Sex)
	return address, nil
}

func (s *AddressBookService) Update(req dto.AddressBookDTO, userID int64) error {
	if req.ID <= 0 {
		return errors.New("地址ID错误")
	}

	if _, err := s.addressBookRepository.FindByIDAndUserID(req.ID, userID); err != nil {
		return err
	}

	address, err := buildAddressBook(req, userID)
	if err != nil {
		return err
	}
	address.ID = req.ID

	if address.IsDefault == 1 {
		if err := s.addressBookRepository.SetDefault(address.ID, userID); err != nil {
			return errors.New("设置默认地址失败")
		}
	}

	if err := s.addressBookRepository.Update(address); err != nil {
		return errors.New("修改地址失败")
	}

	return nil
}

func (s *AddressBookService) SetDefault(id int64, userID int64) error {
	if _, err := s.addressBookRepository.FindByIDAndUserID(id, userID); err != nil {
		return err
	}

	if err := s.addressBookRepository.SetDefault(id, userID); err != nil {
		return errors.New("设置默认地址失败")
	}

	return nil
}

func (s *AddressBookService) Delete(id int64, userID int64) error {
	if _, err := s.addressBookRepository.FindByIDAndUserID(id, userID); err != nil {
		return err
	}

	if err := s.addressBookRepository.Delete(id, userID); err != nil {
		return errors.New("删除地址失败")
	}

	return nil
}

func buildAddressBook(req dto.AddressBookDTO, userID int64) (*model.AddressBook, error) {
	consignee := strings.TrimSpace(req.Consignee)
	if consignee == "" {
		return nil, errors.New("收货人不能为空")
	}

	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		return nil, errors.New("手机号不能为空")
	}
	if !phoneRegexp.MatchString(phone) {
		return nil, errors.New("手机号格式错误")
	}

	sex, err := normalizeAddressSexInput(req.Sex)
	if err != nil {
		return nil, err
	}

	detail := strings.TrimSpace(req.Detail)
	if detail == "" {
		return nil, errors.New("详细地址不能为空")
	}

	isDefault := 0
	if req.IsDefault == 1 {
		isDefault = 1
	}

	return &model.AddressBook{
		UserID:       userID,
		Consignee:    consignee,
		Sex:          sex,
		Phone:        phone,
		ProvinceCode: strings.TrimSpace(req.ProvinceCode),
		ProvinceName: strings.TrimSpace(req.ProvinceName),
		CityCode:     strings.TrimSpace(req.CityCode),
		CityName:     strings.TrimSpace(req.CityName),
		DistrictCode: strings.TrimSpace(req.DistrictCode),
		DistrictName: strings.TrimSpace(req.DistrictName),
		Detail:       detail,
		Label:        strings.TrimSpace(valueToString(req.Label)),
		IsDefault:    isDefault,
	}, nil
}

func normalizeAddressSexInput(sex string) (string, error) {
	value := strings.TrimSpace(sex)
	switch value {
	case "", "0", "男":
		return "0", nil
	case "1", "女":
		return "1", nil
	default:
		return "", errors.New("性别格式错误")
	}
}

func normalizeAddressSexForClient(sex string) string {
	value := strings.TrimSpace(sex)
	switch value {
	case "男":
		return "0"
	case "女":
		return "1"
	default:
		return value
	}
}
