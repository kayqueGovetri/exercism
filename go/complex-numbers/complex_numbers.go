package complexnumbers

import "math"

// Define the Number type that represents a complex number here.
type Number struct {
	real      float64
	imaginary float64
}

// Real returns the real part of the complex number.
func (n Number) Real() float64 {
	return n.real
}

// Imaginary returns the imaginary part of the complex number.
func (n Number) Imaginary() float64 {
	return n.imaginary
}

// Add returns the sum of two complex numbers.
func (n1 Number) Add(n2 Number) Number {
	return Number{
		imaginary: n1.Imaginary() + n2.Imaginary(),
		real:      n1.Real() + n2.Real(),
	}
}

// Subtract returns the difference of two complex numbers.
func (n1 Number) Subtract(n2 Number) Number {
	return Number{
		imaginary: n1.Imaginary() - n2.Imaginary(),
		real:      n1.Real() - n2.Real(),
	}
}

// Multiply returns the product of two complex numbers.
func (n1 Number) Multiply(n2 Number) Number {
	return Number{
		imaginary: (n1.Real() * n2.Imaginary()) + (n1.Imaginary() * n2.Real()),
		real:      (n1.Real() * n2.Real()) - (n1.Imaginary() * n2.Imaginary()),
	}
}

// Times returns the product of a complex number and a real number.
func (n Number) Times(factor float64) Number {
	return Number{
		imaginary: n.Imaginary() * factor,
		real:      n.Real() * factor,
	}
}

// Divide returns the quotient of two complex numbers.
func (n1 Number) Divide(n2 Number) Number {
	denominator := n2.Real()*n2.Real() +
		n2.Imaginary()*n2.Imaginary()
	return Number{
		real:      (n1.Real()*n2.Real() + n1.Imaginary()*n2.Imaginary()) / denominator,
		imaginary: (n1.Imaginary()*n2.Real() - n1.Real()*n2.Imaginary()) / denominator,
	}
}

// Conjugate returns the conjugate of the complex number.
func (n Number) Conjugate() Number {
	return Number{
		imaginary: -n.imaginary,
		real:      n.real,
	}
}

// Abs returns the absolute value of the complex number.
func (n Number) Abs() float64 {
	return math.Sqrt(n.Real()*n.Real() + n.Imaginary()*n.Imaginary())
}

// Exp returns e raised to the power of the complex number.
func (n Number) Exp() Number {
	factor := math.Exp(n.Real())
	return Number{
		imaginary: factor * math.Sin(n.Imaginary()),
		real:      factor * math.Cos(n.Imaginary()),
	}
}
