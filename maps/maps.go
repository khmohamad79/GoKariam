package main
import ("fmt")

func main() {
  	var myCar = map[string]string{"brand": "Ford", "model": "Mustang", "year": "1964"}
  	authInfo := map[string]string{"username": "userrrr", "password": "passsss"}

  	fmt.Printf("%v\n", myCar);
  	fmt.Printf("%v\n", authInfo);

  	// Use make(map[KeyType]ValueType) to properly create a usable, empty map.
	// Avoid writing to maps declared with just var m map[KeyType]ValueType until you've initialized them with make.
	// var m map[string]int
	// m["key"] = 42  // Runtime panic: assignment to entry in nil map

	var newCar = make(map[string]string) // The map is empty now
	newCar["brand"] = "Ford"
	newCar["model"] = "Mustang"
	newCar["year"] = "1964"
	fmt.Printf("%v\n", newCar)	
}