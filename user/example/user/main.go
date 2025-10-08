package main

import (
	"fmt"

	"github.com/S3ergio31/curso-go-seccion-5-sdk/user"
)

func main() {
	userTrans := user.NewHttpClient("http://localhost:8000", "")

	user, _ := userTrans.Get("3b50645b-d813-4ed8-905d-6f1d363aa72f")

	fmt.Println(user)

}
