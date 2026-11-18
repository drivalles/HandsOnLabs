package main

//	"fmt"

//"gorm.io/driver/postgres"
//"gorm.io/gorm"

type Album struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"size:100"`
	Email string `gorm:"uniqueIndex;size:255"`
	Age   int
}

// func connectToPostgreSQL() *gorm.DB {
// 	cxnstr := "host=172.90.8.1 user=postgres password=secret dbname=chinook port=5432 sslmode=disable"
// 	db, err := gorm.Open(postgres.Open(cxnstr), &gorm.Config{})
// 	if err != nil {
// 		log.Fatal("Connection failed:", err)
// 	}

// 	db.AutoMigrate(&Album{})
// 	return db
// }

// func getAlbums []struct (*gorm.DB db, string query){

//    result := db.Raw("SELECT album_id, title FROM albums WHERE artist_id = ?", 1).Scan(&result)
//    return result
// }
