package models

import (
	"bytes"
	"encoding/xml"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/text/encoding/unicode"
)

// 加载模型函数
func LoadModels[T TableModel](dataDir string) []T {
	var zero T
	tableName := zero.TableName()
	filePath := filepath.Join(dataDir, tableName)
	filePath = strings.ReplaceAll(filePath, "*", "")

	data, err := os.ReadFile(filePath)
	if err != nil {
		log.Printf("加载数据失败: %s %v", tableName, err)
		return nil
	}

	// 对于.x16文件，先进行UTF-16解码到UTF-8字节
	if strings.HasSuffix(strings.ToLower(filePath), ".x16") {
		decodedData, err := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder().Bytes(data)
		if err != nil {
			log.Printf("[错误] UTF-16解码失败: %s %v", filePath, err)
			return nil
		}
		data = decodedData
	}

	// 使用Token循环解析，容忍部分不完整内容
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = false
	decoder.CharsetReader = func(enc string, r io.Reader) (io.Reader, error) { return r, nil }

	var results []T
	for {
		tok, tokErr := decoder.Token()
		if tokErr != nil {
			if tokErr == io.EOF {
				break
			}
			log.Printf("[错误] 读取XML Token失败: %s %v (偏移:%d)", filePath, tokErr, decoder.InputOffset())
			break
		}

		switch se := tok.(type) {
		case xml.StartElement:
			if strings.EqualFold(se.Name.Local, "record") {
				var rec T
				if err := decoder.DecodeElement(&rec, &se); err != nil {
					if err == io.EOF {
						log.Printf("[警告] 解析<record>遇到EOF，可能是文件尾部不完整: %s (偏移:%d)", filePath, decoder.InputOffset())
						break
					}
					log.Printf("[错误] 解析<record>失败: %s %v (偏移:%d)", filePath, err, decoder.InputOffset())
					break
				}
				results = append(results, rec)
			}
		}
	}

	log.Printf("加载数据成功: %s %d", tableName, len(results))
	return results
}
