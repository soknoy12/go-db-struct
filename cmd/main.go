package main

import (
	"fmt"

	"DBToStruct/base"
)

func main() {
	// Initialization
	t2t := base.NewTable2Struct()
	// Personalized configuration
	t2t.Config(&base.T2tConfig{
		StructNameToHump: true,
	})
	err := t2t.
		// Specific table if needed, if not then will fetch all
		// Table("user").

		DateToTime(true).
		// 是否添加json tag
		EnableJsonTag(true).
		// Generate the package name of the struct (if it is empty by default, it is named: package model)
		PackageName("model").
		// The key value of the tag field, the default is gorm
		TagKey("gorm:\"column").
		// Whether to add a structure method to obtain the table name
		RealNameMethod("TableName").
		Dsn("username:password@tcp(ip:port)/db_name?charset=utf8").
		Run()

	fmt.Println(err)
}
