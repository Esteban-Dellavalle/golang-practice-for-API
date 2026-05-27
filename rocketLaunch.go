package main

import "fmt"

//This program should basically calculate the TWR formula. If TWR < 1 rocket can't launch. If TWR > 0, rocket launches.
//TWR formula: Thrust/Weight, where Weight is mass*gravity

const gravityOfEarth = 9.81

type Rocket struct {
	mass       float64
	thrust     float64
	weight     float64
	rocketName string
	twr        float64
}

func (r *Rocket) weightCalculation() float64 {
	r.weight = r.mass * gravityOfEarth
	return r.weight
}

func (r *Rocket) thrustToWeightRatio() float64 {
	r.twr = r.thrust / r.weightCalculation()
	return r.twr
}

func (r Rocket) rocketLaunchStatus() {
	if r.twr > 1 {
		fmt.Println("Rocket is launching!!")
	} else {
		fmt.Println("Rocket lacks thrust. Not launching")

	}
}

func main() {

	r := Rocket{
		mass:       10000,
		thrust:     100000,
		rocketName: "Cacho's chariot.",
	}

	fmt.Println(r.thrustToWeightRatio())
	r.rocketLaunchStatus()

}
