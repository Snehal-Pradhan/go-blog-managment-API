package tag_service

import (
	"encoding/json"
	"io"
	"strconv"
	"time"

	"github.com/tealeg/xlsx"

	"my-gin-example/models"
	"my-gin-example/pkg/export"
	myFile "my-gin-example/pkg/file"
	"my-gin-example/pkg/gredis"
	"my-gin-example/service/cache_service"
)

type Tag struct {
	Name       string
	CreatedBy  string
	ModifiedBy string
	State      int

	PageNum  int
	PageSize int
}

func (t *Tag) ExistByName() (bool, error) {
	return models.ExistTagByName(t.Name), nil
}

func (t *Tag) ExistByID(id int) (bool, error) {
	return models.ExistTagByID(id), nil
}

func (t *Tag) Add() error {
	models.AddTag(t.Name, t.State, t.CreatedBy)
	return nil
}

func (t *Tag) Edit(id int) error {
	data := map[string]interface{}{
		"name":        t.Name,
		"modified_by": t.ModifiedBy,
		"state":       t.State,
	}
	models.EditTag(id, data)
	return nil
}

func (t *Tag) Delete(id int) error {
	models.DeleteTag(id)
	return nil
}

func (t *Tag) GetAll() ([]models.Tag, error) {
	cache := cache_service.Tag{
		Name:     t.Name,
		State:    t.State,
		PageNum:  t.PageNum,
		PageSize: t.PageSize,
	}
	key := cache.GetTagsKey()

	if gredis.Exists(key) {
		data, err := gredis.Get(key)
		if err == nil {
			var tags []models.Tag
			json.Unmarshal(data, &tags)
			return tags, nil
		}
	}

	tags := models.GetTags(t.PageNum, t.PageSize, t.getMaps())
	gredis.Set(key, tags, 3600)
	return tags, nil
}

func (t *Tag) Count() (int, error) {
	return models.GetTagTotal(t.getMaps()), nil
}

func (t *Tag) Export() (string, error) {
	tags, err := t.GetAll()
	if err != nil {
		return "", err
	}

	xlFile := xlsx.NewFile()
	sheet, err := xlFile.AddSheet("Tags")
	if err != nil {
		return "", err
	}

	// Header row
	header := sheet.AddRow()
	header.AddCell().Value = "ID"
	header.AddCell().Value = "Name"
	header.AddCell().Value = "State"
	header.AddCell().Value = "CreatedBy"
	header.AddCell().Value = "CreatedOn"

	for _, tag := range tags {
		row := sheet.AddRow()
		row.AddCell().Value = strconv.Itoa(tag.ID)
		row.AddCell().Value = tag.Name
		row.AddCell().Value = strconv.Itoa(tag.State)
		row.AddCell().Value = tag.CreatedBy
		row.AddCell().Value = time.Unix(int64(tag.CreatedOn), 0).Format("2006-01-02 15:04:05")
	}

	fileName := "tags_" + strconv.FormatInt(time.Now().Unix(), 10) + ".xlsx"
	fullPath := export.GetExcelFullPath()

	if err := myFile.IsNotExistMkDir(fullPath); err != nil {
		return "", err
	}

	if err := xlFile.Save(fullPath + fileName); err != nil {
		return "", err
	}

	return fileName, nil
}

func (t *Tag) Import(r io.ReaderAt) error {
	xlsxFile, err := xlsx.OpenReaderAt(r, 0)
	if err != nil {
		return err
	}

	for _, sheet := range xlsxFile.Sheets {
		for i, row := range sheet.Rows {
			if i == 0 {
				continue // skip header
			}
			if len(row.Cells) < 3 {
				continue
			}

			name := row.Cells[0].Value
			state, _ := strconv.Atoi(row.Cells[1].Value)
			createdBy := row.Cells[2].Value

			models.AddTag(name, state, createdBy)
		}
	}

	return nil
}

func (t *Tag) getMaps() map[string]interface{} {
	maps := make(map[string]interface{})
	maps["deleted_on"] = 0
	if t.Name != "" {
		maps["name"] = t.Name
	}
	if t.State >= 0 {
		maps["state"] = t.State
	}
	return maps
}
