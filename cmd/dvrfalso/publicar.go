package main

import (
	"context"
	"log"
	"os/exec"
	"sync"
)

type publicacion struct {
	direccion string
	cancelar  context.CancelFunc
}

func publicarRTMP() func(int, string) {
	binario, _ := exec.LookPath("ffmpeg")
	var mu sync.Mutex
	publicaciones := make(map[int]*publicacion)
	return func(canal int, direccion string) {
		log.Printf("Se guardó la configuración RTMP del canal %d", canal)
		if binario == "" {
			log.Print("ffmpeg no está en el PATH")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if anterior := publicaciones[canal]; anterior != nil {
			if anterior.direccion == direccion {
				return
			}
			anterior.cancelar()
		}
		ctx, cancelar := context.WithCancel(context.Background())
		p := &publicacion{direccion, cancelar}
		publicaciones[canal] = p
		go func() {
			defer cancelar()
			cmd := exec.CommandContext(ctx, binario, "-nostdin", "-loglevel", "error", "-re",
				"-f", "lavfi", "-i", "testsrc2=size=640x360:rate=15", "-c:v", "libx264",
				"-preset", "ultrafast", "-tune", "zerolatency", "-g", "30", "-f", "flv", direccion)
			if err := cmd.Run(); err != nil && ctx.Err() == nil {
				log.Printf("No se pudo publicar el video de prueba del canal %d", canal)
			}
			mu.Lock()
			defer mu.Unlock()
			if publicaciones[canal] == p {
				delete(publicaciones, canal)
			}
		}()
	}
}
