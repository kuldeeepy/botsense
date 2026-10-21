package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

// newChallenge returns a fresh piece of JavaScript and its expected answer. The code lays out a few
// hidden boxes with random sizes and reads back their geometry, so answering needs a real browser
// layout engine (Node, jsdom or a Python port get 0s). Names, order and constants change every session,
// so there is nothing static to copy. Only px and % units are used: user font-size settings can't change it.
func newChallenge() (src, answer string) {
	id := func() string {
		const a = "abcdefghijklmnopqrstuvwxyz"
		b := make([]byte, 2+rnd(4))
		for i := range b {
			b[i] = a[rnd(len(a))]
		}
		return "_" + string(b)
	}
	doc, root, tot, el := id(), id(), id(), id()
	const cw = 400 // container width, so a % margin is a whole number of px
	salt := rnd(1 << 30)
	total := 0
	var boxes []string
	for i, n := 0, 3+rnd(3); i < n; i++ {
		p, b := rnd(20), rnd(10)
		w := 2*p + 2*b + 10 + rnd(150)
		border := rnd(2) == 0
		scale := []float64{0.5, 1.25, 1.5, 2}[rnd(4)]
		mpx, mpc := rnd(50), 5*rnd(10)
		k1, k2 := 1+rnd(7), 1+rnd(7)
		ow := w
		if !border {
			ow = w + 2*p + 2*b
		}
		total += int(float64(ow)*scale*4)*k1 + ow*k2 + mpx + mpc*cw/100
		sizing := "content-box"
		if border {
			sizing = "border-box"
		}
		boxes = append(boxes, fmt.Sprintf(
			`%s=%s.createElement('div');%s.style.cssText='box-sizing:%s;display:block;width:%dpx;padding:%dpx;border:%dpx solid #000;margin-left:calc(%dpx + %d%%);transform:scale(%g)';%s.appendChild(%s);%s+=Math.round(%s.getBoundingClientRect().width*4)*%d+%s.offsetWidth*%d+Math.round(parseFloat(getComputedStyle(%s).marginLeft));`,
			el, doc, el, sizing, w, p, b, mpx, mpc, scale, root, el, tot, el, k1, el, k2, el))
	}
	src = fmt.Sprintf(`var %s=document,%s=%s.createElement('div'),%s=0,%s;%s.style.cssText='position:absolute;left:-99999px;top:0;width:%dpx;visibility:hidden';%s.body.appendChild(%s);%s%s.remove();return String((%s^%d)>>>0);`,
		doc, root, doc, tot, el, root, cw, doc, root, strings.Join(boxes, ""), root, tot, salt)
	return src, fmt.Sprint(uint32(total ^ salt))
}

func rnd(n int) int {
	v, _ := rand.Int(rand.Reader, big.NewInt(int64(n)))
	return int(v.Int64())
}
