package main

import ("fmt")

func main(){

var name string
fmt.Println("name khod ra vared konid")
fmt.Scanln(&name)

var female string
fmt.Println("name khanevadegi khod ra vared konid")
fmt.Scanln(&female)

var age int
fmt.Println("sene khod ra vared konid")
fmt.Scanln(&age)

if age < 18 {fmt.Println("shoma be sene ghanoni naresidid")
}else{fmt.Println("khosh amadid", name)}

var email string
fmt.Println("email khod ra vvared konid")
fmt.Scanln(&email)
fmt.Println("email shoma:",email)

var phone string
fmt.Println("shomare telefone khod raa vared konid")
fmt.Scanln(&phone)
 const red ="\033[31m"
 const green ="\033[32m"
 const reset ="\033[0m"
if len(phone) ==11 && phone[:2]== "09"{
	fmt.Printf("%ssabtename shoma anjam shod%s",green,reset)
}else{fmt.Printf("%seror!shomare bayad b a 09 shoro she%s",red,reset)}

}