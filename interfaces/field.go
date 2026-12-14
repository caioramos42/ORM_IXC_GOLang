package interfaces

type IField[T any] interface {
	Get() T
}
