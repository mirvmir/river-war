package main

import "context"

// Strategy — кто отвечает за действия игрока (§4.1). Реализация спрашивает
// человека через терминал; цикл (§4.4) про неё ничего не знает.
type Strategy interface {
	// Placement возвращает числовую расстановку вида «3:8 2:15 1:2».
	Placement(ctx context.Context, state StateResponse) (string, error)
	// Shot возвращает позицию выстрела 0..fieldSize-1.
	Shot(ctx context.Context, state StateResponse) (int, error)
}
