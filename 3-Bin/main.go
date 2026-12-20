package main

import (
	"flag"
	"fmt"
	"json-cloud-cli/api"
	"json-cloud-cli/config"
	"json-cloud-cli/file"
	"json-cloud-cli/storage"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		panic(err.Error())
	}

	flags := map[string]*bool{
		"create": flag.Bool("create", false, "Флаг создания бина"),
		"update": flag.Bool("update", false, "Флаг обновления бина"),
		"delete": flag.Bool("delete", false, "Флаг удаления бина"),
		"get":    flag.Bool("get", false, "Флаг получения бина"),
		"list":   flag.Bool("list", false, "Флаг получения списка бинов"),
	}

	fil := flag.String("file", "", "Файл для отправки")
	name := flag.String("name", "", "Имя файла")
	id := flag.String("id", "", "Идентификатор бина")
	flag.Parse()

	count := 0
	for _, value := range flags {
		if *value {
			count++
		}
	}
	if count > 1 {
		fmt.Println("Необходимо указать только одну команду за один раз")
		return
	}

	storageJson := storage.NewStorage("data.json")
	client := api.NewClient("https://api.jsonbin.io/v3", *config.NewConfig("API_KEY", "ACCESS_KEY"))

	switch {
	case *flags["create"]:
		if *fil == "" || *name == "" {
			fmt.Println("Не переданы обязательные ключи для create: file и name")
			return
		}
		data, err := file.ReadFile(*fil)
		if err != nil {
			fmt.Printf("Не удалось прочитать файл %s\n", *fil)
			return
		}
		bin, err := client.CreateBin(data, *name)
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		if err := storageJson.SaveBin(bin); err != nil {
			fmt.Println(err.Error())
			return
		}
		fmt.Println("Бин успешно создан! ID:", bin.Id)

	case *flags["update"]:
		if *fil == "" || *id == "" {
			fmt.Println("Не переданы обязательные ключи для update: file и id")
			return
		}
		data, err := file.ReadFile(*fil)
		if err != nil {
			fmt.Printf("Не удалось прочитать файл %s\n", *fil)
			return
		}
		if err := client.UpdateBin(*id, data); err != nil {
			fmt.Println(err.Error())
			return
		}
		fmt.Println("Бин успешно обновлен")

	case *flags["delete"]:
		if *id == "" {
			fmt.Println("Не передан обязательный ключ для delete: id")
			return
		}
		if err := client.DeleteBin(*id); err != nil {
			fmt.Println(err.Error())
			return
		}
		if err := storageJson.DeleteBin(*id); err != nil {
			fmt.Println(err.Error())
			return
		}
		fmt.Println("Бин успешно удален")

	case *flags["get"]:
		if *id == "" {
			fmt.Println("Не передан обязательный ключ для get: id")
			return
		}
		bin, err := client.GetBin(*id)
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		fmt.Println(bin)

	case *flags["list"]:
		binList, err := storageJson.GetBins()
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		if len(binList.Items) == 0 {
			fmt.Println("Список бинов пуст")
			return
		}
		for _, bin := range binList.Items {
			fmt.Printf("Id: %s, Name: %s\n", bin.Id, bin.Name)
		}

	default:
		flag.Usage()
	}
}
