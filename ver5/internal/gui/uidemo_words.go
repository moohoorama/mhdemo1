package gui

func init() { demos["words"] = demoWords }

// demoWords shows every kind of word over a unit through the calls the battle uses: brush glyphs for the
// numbers, EXP and 막음!, wordFace for statuses, skills, HP and MP, 상태 회복 and the trait learnt, money in green.
func demoWords(d *Demo) error {
	if err := d.battle(d.stage); err != nil {
		return err
	}
	ally, enemy, err := d.pair()
	if err != nil {
		return err
	}
	d.setHP(enemy, .78)
	d.setHP(ally, .36)
	d.g.sync(d.g.S.View())
	a, e := func() *unitVis { return d.g.vis[ally] }, func() *unitVis { return d.g.vis[enemy] }
	d.step = func(f int) {
		switch f {
		case 30:
			d.hit(ally, enemy, .78, .24, false)
		case 120:
			d.hit(ally, ally, .36, .86, false)
		case 190:
			d.g.sayBrush(a(), "EXP +12")
			d.g.sayBrush(e(), "막음!")
			d.g.say(e(), "공격 -20%")
		case 260:
			d.hit(ally, enemy, .78, .08, true)
		case 340:
			d.g.say(a(), "화진")
			d.g.say(a(), "MP -12")
		case 410:
			d.g.say(a(), "방어 +20%")
			d.g.say(a(), "이동력 -1")
			d.g.say(e(), "혼란")
			d.g.say(e(), "침식")
		case 480:
			d.g.sayMoney(a(), 50)
			d.g.say(a(), "학습: 공격전술")
		case 550:
			d.g.say(a(), "상태 회복")
			d.g.say(a(), "HP +40")
			d.g.say(e(), "격려")
		}
	}
	return nil
}
