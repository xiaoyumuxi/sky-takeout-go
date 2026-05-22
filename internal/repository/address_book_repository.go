package repository

import (
	"errors"
	"sky-takeout-go/internal/model"

	"gorm.io/gorm"
)

type AddressBookRepository struct {
	db *gorm.DB
}

func NewAddressBookRepository(db *gorm.DB) *AddressBookRepository {
	return &AddressBookRepository{
		db: db,
	}
}

func (r *AddressBookRepository) Save(address *model.AddressBook) error {
	return r.db.Create(address).Error
}

func (r *AddressBookRepository) ListByUserID(userID int64) ([]model.AddressBook, error) {
	var addresses []model.AddressBook

	if err := r.db.Where("user_id = ?", userID).Order("is_default DESC, id DESC").Find(&addresses).Error; err != nil {
		return nil, err
	}

	return addresses, nil
}

func (r *AddressBookRepository) FindByIDAndUserID(id int64, userID int64) (*model.AddressBook, error) {
	var address model.AddressBook

	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&address).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("地址不存在")
		}
		return nil, err
	}

	return &address, nil
}

func (r *AddressBookRepository) FindDefaultByUserID(userID int64) (*model.AddressBook, error) {
	var address model.AddressBook

	err := r.db.Where("user_id = ? AND is_default = ?", userID, 1).First(&address).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("默认地址不存在")
		}
		return nil, err
	}

	return &address, nil
}

func (r *AddressBookRepository) Update(address *model.AddressBook) error {
	return r.db.Model(&model.AddressBook{}).
		Where("id = ? AND user_id = ?", address.ID, address.UserID).
		Updates(map[string]interface{}{
			"consignee":     address.Consignee,
			"sex":           address.Sex,
			"phone":         address.Phone,
			"province_code": address.ProvinceCode,
			"province_name": address.ProvinceName,
			"city_code":     address.CityCode,
			"city_name":     address.CityName,
			"district_code": address.DistrictCode,
			"district_name": address.DistrictName,
			"detail":        address.Detail,
			"label":         address.Label,
			"is_default":    address.IsDefault,
		}).Error
}

func (r *AddressBookRepository) SetDefault(id int64, userID int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.AddressBook{}).
			Where("user_id = ?", userID).
			Update("is_default", 0).Error; err != nil {
			return err
		}

		if err := tx.Model(&model.AddressBook{}).
			Where("id = ? AND user_id = ?", id, userID).
			Update("is_default", 1).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *AddressBookRepository) Delete(id int64, userID int64) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.AddressBook{}).Error
}
