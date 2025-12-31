package data

type Datastructure struct {
	Name        string `json:"name"`
	Age         int16  `json:"age"`
	Phonenumber int64  `json:"phonenumber"`
	Password    string `json:"password"`
}
var list []Datastructure

func Add_data(data Datastructure) {
	list = append(list, data)
}



func Getall() []Datastructure{
	return  list
}