package main

func main() {

	httpServer := NewHttpServer(":8000")
	go httpServer.Run() // because this is blocking, we add it into a goroutine

	gRPCServer := NewGRPCServer(":9000")
	gRPCServer.Run()
}
