package reportgenerator

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

const (
	BufferLimit = 10 * 1024 * 1024 // 10 MB buffer en memoria
)

// SpillWriter escribe en memoria hasta BufferLimit, luego spill a disco temporal
type SpillWriter struct {
	buffer  bytes.Buffer
	file    *os.File
	tmpPath string
	written int64
	spilled bool
}

func NewSpillWriter() (*SpillWriter, error) {
	return &SpillWriter{
		buffer:  bytes.Buffer{},
		spilled: false,
	}, nil
}

func (sw *SpillWriter) Write(p []byte) (n int, err error) {
	newSize := sw.written + int64(len(p))

	// Si aún cabe en buffer y no hemos spilled
	if !sw.spilled && newSize <= BufferLimit {
		n, err = sw.buffer.Write(p)
		sw.written += int64(n)
		return
	}

	// Primera vez que excedemos: crear archivo temporal
	if !sw.spilled {
		if err = sw.spillToDisk(); err != nil {
			return 0, fmt.Errorf("failed to create temp file: %w", err)
		}
	}

	// Escribir al archivo
	n, err = sw.file.Write(p)
	sw.written += int64(n)
	return
}

// spillToDisk vuelca el buffer actual a un archivo temporal
func (sw *SpillWriter) spillToDisk() error {
	// Crear archivo temporal con prefijo descriptivo
	tmpFile, err := os.CreateTemp("", "medical_report_*.csv")
	if err != nil {
		return err
	}

	sw.file = tmpFile
	sw.tmpPath = tmpFile.Name()
	sw.spilled = true

	// Volcar contenido del buffer al archivo
	if sw.buffer.Len() > 0 {
		if _, err := sw.file.Write(sw.buffer.Bytes()); err != nil {
			sw.file.Close()
			os.Remove(sw.tmpPath)
			return err
		}
		// Liberar memoria del buffer
		sw.buffer.Reset()
	}

	return nil
}

// Bytes retorna el contenido completo (desde buffer o archivo)
func (sw *SpillWriter) Bytes() ([]byte, error) {
	if !sw.spilled {
		// Todo está en memoria
		return sw.buffer.Bytes(), nil
	}

	// Cerrar archivo para asegurar flush
	if sw.file != nil {
		if err := sw.file.Close(); err != nil {
			return nil, err
		}
	}

	// Leer archivo completo
	data, err := os.ReadFile(sw.tmpPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read temp file: %w", err)
	}

	return data, nil
}

// WriteTo escribe el contenido a otro writer (optimizado para streaming)
func (sw *SpillWriter) WriteTo(w io.Writer) (int64, error) {
	if !sw.spilled {
		// Escribir desde buffer
		n, err := w.Write(sw.buffer.Bytes())
		return int64(n), err
	}

	// Cerrar y reabrir para lectura
	if sw.file != nil {
		sw.file.Close()
	}

	file, err := os.Open(sw.tmpPath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	// Copiar archivo al writer (streaming eficiente)
	return io.Copy(w, file)
}

// Cleanup elimina el archivo temporal si existe
func (sw *SpillWriter) Cleanup() error {
	if sw.file != nil {
		sw.file.Close()
	}

	if sw.spilled && sw.tmpPath != "" {
		if err := os.Remove(sw.tmpPath); err != nil && !os.IsNotExist(err) {
			return err
		}
	}

	return nil
}

// Size retorna el tamaño total escrito
func (sw *SpillWriter) Size() int64 {
	return sw.written
}

// IsSpilled indica si se usó disco temporal
func (sw *SpillWriter) IsSpilled() bool {
	return sw.spilled
}
