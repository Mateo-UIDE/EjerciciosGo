package main

import "fmt"

type InformacionProducto interface {
	MostrarInfo() string
}

type ProductoBase struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func (p ProductoBase) MostrarInfo() string {
	return fmt.Sprintf("ID: %d | Nombre: %s | Precio: $%.2f | Cantidad: %d",
		p.ID, p.Nombre, p.Precio, p.Cantidad)
}

type Electronico struct {
	ProductoBase  
	GarantiaMeses int
}

func (e Electronico) MostrarInfo() string {
	return fmt.Sprintf("[Electrónico] %s | Garantía: %d meses",
		e.ProductoBase.MostrarInfo(), e.GarantiaMeses)
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func (a Alimento) MostrarInfo() string {
	return fmt.Sprintf("[Alimento]    %s | Expira: %s",
		a.ProductoBase.MostrarInfo(), a.FechaExpiracion)
}

func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) Electronico {
	return Electronico{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		GarantiaMeses: garantia,
	}
}

func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExp string) Alimento {
	return Alimento{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		FechaExpiracion: fechaExp,
	}
}

type Inventario struct {
	Productos []InformacionProducto
}

func (inv *Inventario) AgregarProducto(p InformacionProducto) {
	inv.Productos = append(inv.Productos, p)
}

func (inv *Inventario) ListarProductos() {
	if len(inv.Productos) == 0 {
		fmt.Println("El inventario está vacío.")
		return
	}
	fmt.Println("========== INVENTARIO ==========")
	for i, p := range inv.Productos {
		fmt.Printf("%d. %s\n", i+1, p.MostrarInfo())
	}
	fmt.Printf("Total de productos registrados: %d\n", len(inv.Productos))
}


func main() {
	inventario := Inventario{}

	laptop := NuevoProductoElectronico(1, "Laptop Lenovo", 850.99, 10, 24)
	celular := NuevoProductoElectronico(2, "Celular Samsung", 499.50, 25, 12)
	leche := NuevoProductoAlimento(3, "Leche Entera 1L", 1.25, 100, "2026-12-15")
	arroz := NuevoProductoAlimento(4, "Arroz 2kg", 2.80, 60, "2027-06-30")

	generico := ProductoBase{ID: 5, Nombre: "Bolsa reutilizable", Precio: 0.75, Cantidad: 200}

	inventario.AgregarProducto(laptop)
	inventario.AgregarProducto(celular)
	inventario.AgregarProducto(leche)
	inventario.AgregarProducto(arroz)
	inventario.AgregarProducto(generico)

	inventario.ListarProductos()

	fmt.Println("\n--- Acceso a campos promovidos ---")
	fmt.Printf("Nombre de la laptop: %s (accedido como laptop.Nombre)\n", laptop.Nombre)
	fmt.Printf("Info base de la leche: %s\n", leche.ProductoBase.MostrarInfo())
}
