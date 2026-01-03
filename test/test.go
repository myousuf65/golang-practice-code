package main


func createMap() map[string]int {
	return make(map[string]int)
}

func main(){
	mp := createMap()

	mp["apple"] = 100

	delete(mp, "banana")

}
