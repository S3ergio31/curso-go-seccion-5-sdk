package main

import (
	"fmt"

	"github.com/S3ergio31/curso-go-seccion-5-sdk/course"
)

func main() {
	courseTrans := course.NewHttpClient("http://localhost:8001", "")

	user, _ := courseTrans.Get("a534acc3-5304-4cbd-a7ca-b7039a51a775")

	fmt.Println(user)

}
