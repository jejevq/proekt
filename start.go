package main

import (
 "bufio"
 "fmt"
 "os"
 "strings"
)

func main() {
 var MySqlRootPass string
 var MySqlDatabase string
 var DBPassword string
 var DBHost string
 var DBPort string
 var DBName string
 var DBUser string

 reader := bufio.NewReader(os.Stdin)

 fmt.Println("Здравствуйте, это программа для заполнения .env файла")

 for {
  fmt.Print("Введите пароль от рута в MySQL: ")
  input, _ := reader.ReadString('\n')
  input = strings.TrimSpace(input)
  if input != "" {
   MySqlRootPass = input
   break
  }
  fmt.Println("Ошибка: строка не может быть пустой. Попробуйте снова.")
 }

 for {
  fmt.Print("Введите MYSQL_DATABASE: ")
  input, _ := reader.ReadString('\n')
  input = strings.TrimSpace(input)
  if input != "" {
   MySqlDatabase = input
   break
  }
  fmt.Println("Ошибка: строка не может быть пустой. Попробуйте снова.")
 }

 for {
  fmt.Print("Введите DB_USER: ")
  input, _ := reader.ReadString('\n')
  input = strings.TrimSpace(input)
  if input != "" {
   DBUser = input
   break
  }
  fmt.Println("Ошибка: строка не может быть пустой. Попробуйте снова.")
 }

 for {
  fmt.Print("Введите DB_PASSWORD: ")
  input, _ := reader.ReadString('\n')
  input = strings.TrimSpace(input)
  if input != "" {
   DBPassword = input
   break
  }
  fmt.Println("Ошибка: строка не может быть пустой. Попробуйте снова.")
 }

 for {
  fmt.Print("Введите DB_HOST: ")
  input, _ := reader.ReadString('\n')
  input = strings.TrimSpace(input)
  if input != "" {
   DBHost = input
   break
  }
  fmt.Println("Ошибка: строка не может быть пустой. Попробуйте снова.")
 }

 for {
  fmt.Print("Введите DB_PORT: ")
  input, _ := reader.ReadString('\n')
  input = strings.TrimSpace(input)
  if input != "" {
   DBPort = input
   break
  }
  fmt.Println("Ошибка: строка не может быть пустой. Попробуйте снова.")
 }

 for {
  fmt.Print("Введите DB_NAME: ")
  input, _ := reader.ReadString('\n')
  input = strings.TrimSpace(input)
  if input != "" {
   DBName = input
   break
  }
  fmt.Println("Ошибка: строка не может быть пустой. Попробуйте снова.")
 }

 f, _ := os.Create(".env")
 f.WriteString("MYSQL_ROOT_PASSWORD=" + MySqlRootPass + "\n")
 f.WriteString("MYSQL_DATABASE=" + MySqlDatabase + "\n")
 f.WriteString("DB_USER=" + DBUser + "\n")
 f.WriteString("DB_PASSWORD=" + DBPassword + "\n")
 f.WriteString("DB_HOST=" + DBHost + "\n")
 f.WriteString("DB_PORT=" + DBPort + "\n")
 f.WriteString("DB_NAME=" + DBName + "\n")
 f.Close()
}
