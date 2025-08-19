package utils

import "fmt"

type school struct {
	namasekolah string
	jurusan     string
}
type data struct {
	nama   string
	foto   string
	email  string
	umur   uint
	noHp   uint
	status bool
	list   []school
}

func DataDiri() {
	cristian := data{
		nama:   "Cristian",
		foto:   "cristian.jpg",
		email:  "cristianyulmaw@gmail.com",
		umur:   24,
		noHp:   1234567890,
		status: false,
		list: []school{
			{
				namasekolah: "SMA 1 Jepara",
				jurusan:     "IPS",
			},
		},
	}
	fmt.Println("Nama:", cristian.nama)
	fmt.Println("Foto:", cristian.foto)
	fmt.Println("Email:", cristian.email)
	fmt.Println("Umur:", cristian.umur)
	fmt.Println("No HP:", cristian.noHp)
	fmt.Println("Status:", cristian.status)
	fmt.Println("Sekolah:")
	for _, s := range cristian.list {
		fmt.Println(" -", s.namasekolah, "(", s.jurusan, ")")
	}
}
