package shapes

import "math"

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct{
	Width float64
	Height float64
}

type Circle struct{
	Radius float64
}

type Square struct{
	Side float64
}

type Triangle struct{
	A float64
	B float64
	C float64
}

//Rectangle

func (r Rectangle) Area() float64{
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64{
	return 2 * (r.Width + r.Height)
}

//Circle

func (c Circle) Area() float64{
	return c.Radius * math.Pi() * c.Radius
}

func (c Circle) Perimeter() float64{
	return 2 * math.Pi() * c.Radius
}

//Square

func (s Square) Area() float64{
	return s.Side * s.Side
}

func (s Square) Perimeter() float64{
	return 4 * s.Side
}

//triangle

func (t Triangle) Area() float64{
	p := (t.A + t.B + t.C) / 2

	return math.Sqrt(p * (p - t.A) * (p - t.B) * (p - t.C))
}

func (t Triangle) Perimeter() float64{
	return t.A + t.B + t.B
}