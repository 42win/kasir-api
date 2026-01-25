inisialisasi project
```sh
go mod init kasir-api
```

buat file baru main.go
```sh
package main

import (
	"net/http"
)

func main(){

}
```

isi lengkapnya
```sh
package main

import (
	"net/http"
	"fmt"
)

func main(){
	fmt.Println("Server running di localhost:9090")
	err := http.ListenAndServe(":9090", nil)
	if err != nil{
		fmt.Println("Gagal running server")
	}
}
```

run
```sh
go run main.go
```

build
```sh
go build
```