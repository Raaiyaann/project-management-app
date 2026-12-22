// membuat custome type tipe data

// catatan alasan mengapa buat tipe data khusus ini:
// kenapa tidak lansugn menggunakan []uuid.UUID saja untuk simpan banyak uuid?
// ALASANNYA, kita ingin buat tugas atau fungsi khusus pada tipe data kostum yang nantinya itu berguna untuk projek yang sedang dikembangkan
// jadi kita bisa buat method yang spesifik

// intinya adalah: membuat tipe data custom UUIDArray, itu bukan hanya sekadar menyimpan uuid aja, tapi mempunyai kemampuan yang lain
package types

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type UUIDArray []uuid.UUID // ini mendefinisikan tipe data baru yang bernama "UUIDArray" dapat menampung banyak uuid karena diberikan tipe data slice []uuid.UUID bawaan golang

// interface{} artinya variabel value itu bisa menerima tipe data apa saja
// fungsi DB -> Go
func (a *UUIDArray) Scan(value interface{}) error { // ini fungsi untuk mengecek (scan) data mentah dari DB menjadi UUIDArray
	// tahap 1 (buat logika untuk cek data yang di pass ke parameter)
	var str string

	switch v := value.(type) {
	case []byte:
		str = string(v)
	case string:
		str = v
	default:
		return errors.New("failed to parse UUIDArray: unsupport data type")
	}

	// tahap 2 (memisahkan kurung kurawal dan uuid yang ada di array)
	str = strings.TrimPrefix(str, "{")
	str = strings.TrimSuffix(str, "}")
	parts := strings.Split(str, ",") // mengambil beberapa bagian dari uuid yang ada

	*a = make(UUIDArray, 0, len(parts))
	for _, s := range parts {
		s = strings.TrimSpace(strings.Trim(s, `"`))
		if s == "" {
			continue
		}
		u, err := uuid.Parse(s)
		if err != nil {
			return fmt.Errorf("invalid uuid in array: %v", err)
		}
		*a = append(*a, u)
	}
	return nil
}

// membuat fungsi mengubah value di uuidArray jadi format postgers
// fungsi ini tidak menggunakan pointer untuk variabelnya, karena kita tidak ingin merubah nilai memori aslinya,
// fungsi ini hanya membuat nilainya jadi format postgres

// FUNGSI GO -> DB
func (a UUIDArray) Value() (driver.Value, error) { // return type data driver ini ketentuan dari dbms nya untuk bisa disimpan ke database.
	// cek apakah sudah ada nilai pada uuidarraynya atau belum
	if len(a) == 0 {
		return "{}", nil
	}
	postgreFormat := make([]string, 0, len(a))
	for _, IDvalue := range a {
		postgreFormat = append(postgreFormat, fmt.Sprintf(`"%s"`, IDvalue.String()))
	}
	return "{" + strings.Join(postgreFormat, ",") + "}", nil
}

// selanjutnya itu fungsi untuk gorm memperlakukan data yang akan dimasukan ke database itu jadi type apa
func (UUIDArray) GormDataType() string {
	return "uuid[]"
}

// kapanpun ada field/variabel dengan type data UUIDArray, nanti gormnya akan otomatis memperlakukan datanya sebagai uuid[] di database saat automigrate
// jadi saat buat model dengan tipe data UUIDArray tidak perlu lagi secara explisit definisikas gormnya
