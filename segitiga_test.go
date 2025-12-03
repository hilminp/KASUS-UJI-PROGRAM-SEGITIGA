package main

import (
	"testing"
)

// Test Case untuk Tidak Ada Segitiga (Bilangan negatif atau 0)
func TestInvalidTriangleNegative(t *testing.T) {
	result := classifyTriangle(-1, 2, 3)
	expected := "Tidak ada segitiga yang dapat dibentuk."
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInvalidTriangleZero(t *testing.T) {
	result := classifyTriangle(0, 2, 3)
	expected := "Tidak ada segitiga yang dapat dibentuk."
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInvalidTriangleTwoZero(t *testing.T) {
	result := classifyTriangle(2, 0, 3)
	expected := "Tidak ada segitiga yang dapat dibentuk."
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// Test Case untuk Triangle Inequality (sisi terbesar >= jumlah dua sisi lainnya)
func TestInvalidTriangleInequalityEqual(t *testing.T) {
	result := classifyTriangle(1, 2, 3)
	expected := "Tidak ada segitiga yang dapat dibentuk."
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInvalidTriangleInequalityGreater(t *testing.T) {
	result := classifyTriangle(1, 2, 5)
	expected := "Tidak ada segitiga yang dapat dibentuk."
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// Test Case untuk Segitiga Sama Sisi (a=b=c)
func TestEquilateralTriangleInteger(t *testing.T) {
	result := classifyTriangle(5, 5, 5)
	expected := "Segitiga Sama Sisi (Equilateral)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestEquilateralTriangleFloat(t *testing.T) {
	result := classifyTriangle(5.0, 5.0, 5.0)
	expected := "Segitiga Sama Sisi (Equilateral)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// Test Case untuk Segitiga Sama Sisi dengan bilangan pecahan (toleransi 1%)
func TestEquilateralTriangleFraction(t *testing.T) {
	result := classifyTriangle(2.99, 3.01, 3.00)
	expected := "Segitiga Sama Sisi (Equilateral)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// Test Case untuk Segitiga Sama Kaki (2 sisi sama, bukan sama sisi)
func TestIsoscelesTriangleInteger(t *testing.T) {
	result := classifyTriangle(5, 5, 7)
	expected := "Segitiga Sama Kaki (Isosceles)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestIsoscelesTriangleAB(t *testing.T) {
	result := classifyTriangle(3, 3, 4)
	expected := "Segitiga Sama Kaki (Isosceles)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestIsoscelesTriangleBC(t *testing.T) {
	result := classifyTriangle(4, 3, 3)
	expected := "Segitiga Sama Kaki (Isosceles)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestIsoscelesTriangleAC(t *testing.T) {
	result := classifyTriangle(3, 4, 3)
	expected := "Segitiga Sama Kaki (Isosceles)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// Test Case untuk Segitiga Siku-Siku (Pythagoras)
func TestRightTriangleInteger(t *testing.T) {
	result := classifyTriangle(3, 4, 5)
	expected := "Segitiga Siku-Siku (Right Triangle)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestRightTriangleInteger2(t *testing.T) {
	result := classifyTriangle(5, 12, 13)
	expected := "Segitiga Siku-Siku (Right Triangle)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// Test Case untuk Segitiga Bebas (Scalene - tidak sama sisi, sama kaki, atau siku-siku)
func TestScaleneTriangleInteger(t *testing.T) {
	result := classifyTriangle(3, 4, 6)
	expected := "Segitiga Bebas (Scalene)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestScaleneTriangleInteger2(t *testing.T) {
	result := classifyTriangle(2, 3, 4)
	expected := "Segitiga Bebas (Scalene)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// Test Case Tambahan dengan Bilangan Pecahan
func TestScaleneTriangleFraction(t *testing.T) {
	result := classifyTriangle(2.5, 3.7, 4.2)
	expected := "Segitiga Bebas (Scalene)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestIsoscelesTriangleFraction(t *testing.T) {
	result := classifyTriangle(5.5, 5.5, 8.0)
	expected := "Segitiga Sama Kaki (Isosceles)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// Test Case untuk edge case bilangan bulat vs pecahan
func TestEquilateralVerySmallFraction(t *testing.T) {
	result := classifyTriangle(10.0, 10.01, 10.02)
	expected := "Segitiga Sama Sisi (Equilateral)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// Test Case untuk bilangan negatif pada salah satu sisi
func TestInvalidTriangleNegativeC(t *testing.T) {
	result := classifyTriangle(3, 4, -5)
	expected := "Tidak ada segitiga yang dapat dibentuk."
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// Test Case untuk ketiga sisi sama besar (Equilateral)
func TestEquilateralTriangleLarge(t *testing.T) {
	result := classifyTriangle(100, 100, 100)
	expected := "Segitiga Sama Sisi (Equilateral)"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}
