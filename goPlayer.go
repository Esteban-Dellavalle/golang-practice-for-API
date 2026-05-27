package main

import "fmt"

type Player struct {
	name   string
	health int
	alive  bool
}

func (p *Player) TakeDamage(damageAmount int) {
	p.health -= damageAmount

	if p.health <= 0 {
		p.alive = false
		fmt.Printf("Damaged for %d points. Player is dead.\n", damageAmount)
		p.health = 0
		return
	}
	fmt.Printf("Damaged for %d points. Your health now is: %d.\n", damageAmount, p.health)
}

func (p *Player) HealPlayer(healAmount int) {
	if p.alive == true {
		p.health += healAmount
		fmt.Printf("You healed the player by %d points. The player now has %d HP.\n", healAmount, p.health)
	} else {
		fmt.Println("Hey, I'm a healer. I don't do miracles. This fucker is dead. Can't heal what's not alive.")
	}
}

func (p Player) GetStatus() string {
	return fmt.Sprintf("Player name: %s | Health: %d | Is alive: %t.\n", p.name, p.health, p.alive)
}

/*
func main() {

	p := Player{
		name:   "Esteban",
		health: 0,
		alive:  true,
	}

	p.TakeDamage((30))
	p.HealPlayer(20)
	fmt.Println(p.GetStatus())
	p.TakeDamage((80))
	fmt.Println(p.GetStatus())
	p.TakeDamage((999))
	p.HealPlayer(100)
	fmt.Println(p.GetStatus())

}
*/
