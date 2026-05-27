package main

import "fmt"

type gun struct {
	gunType string
	caliber int
}
type bow struct {
	material string
}

type weapon interface {
	Shoots() string
}

func (b bow) Shoots() string {
	return "FWISH"
}
func (r gun) Shoots() string {
	return "PUM PUM"
}
func shootSound(w weapon) {
	fmt.Println(w.Shoots())
}

/*func main() {

	r := gun{gunType: "Rifle", caliber: 12}
	b := bow{material: "Wood"}

	fmt.Println("This weapon is a:", r.gunType)
	fmt.Println("It is caliber:", r.caliber)
	fmt.Println("This is a bow made of:", b.material)

	shootSound(r)
	shootSound(b)

}
*/
