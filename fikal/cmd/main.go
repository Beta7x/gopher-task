package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/yourusername/gopher-task/pkg/todo"
)

// Helper agar input tidak tersisa newline
func readLine(reader *bufio.Reader) string {
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func main() {
	mgr := todo.NewManager()
	reader := bufio.NewReader(os.Stdin)

	// Data awal
	mgr.Add("Belajar Golang")
	mgr.Add("Buat TODO CLI")

	for {
		fmt.Println("===== TODO CLI APP =====")
		fmt.Println("1. Tambah Todo")
		fmt.Println("2. Tampilkan Todo")
		fmt.Println("3. Tandai Selesai")
		fmt.Println("4. Hapus Todo")
		fmt.Println("5. Update Todo")
		fmt.Println("6. Keluar")
		fmt.Print("Pilih menu: ")

		choice := readLine(reader)

		switch choice {
		case "1":
			fmt.Print("Masukkan judul todo: ")
			title := readLine(reader)
			if title == "" {
				fmt.Println("Judul tidak boleh kosong\n")
				continue
			}
			t := mgr.Add(title)
			fmt.Printf("✅ Todo '%s' berhasil ditambahkan (ID %d)\n\n", t.Title, t.ID)

		case "2":
			list := mgr.List()
			if len(list) == 0 {
				fmt.Println("Belum ada todo.\n")
				continue
			}
			fmt.Println("Daftar Todo:")
			for _, t := range list {
				fmt.Println(todo.FormatTodo(t))
			}
			fmt.Println()

		case "3":
			fmt.Print("Masukkan ID yang akan ditandai selesai: ")
			idStr := readLine(reader)
			id, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("❌ ID tidak valid\n")
				continue
			}
			err = mgr.MarkDone(id)
			if err != nil {
				fmt.Println("❌ Gagal:", err)
			} else {
				fmt.Println("✅ Todo berhasil ditandai selesai\n")
			}

		case "4":
			fmt.Print("Masukkan ID yang akan dihapus: ")
			idStr := readLine(reader)
			id, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("❌ ID tidak valid\n")
				continue
			}
			err = mgr.Delete(id)
			if err != nil {
				fmt.Println("❌ Gagal:", err)
			} else {
				fmt.Println("🗑️ Todo berhasil dihapus\n")
			}

		case "5":
			fmt.Print("Masukkan ID yang akan diupdate: ")
			idStr := readLine(reader)
			id, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("❌ ID tidak valid\n")
				continue
			}
			fmt.Print("Masukkan judul baru: ")
			newTitle := readLine(reader)
			if newTitle == "" {
				fmt.Println("Judul tidak boleh kosong\n")
				continue
			}
			err = mgr.Update(id, newTitle)
			if err != nil {
				fmt.Println("❌ Gagal:", err)
			} else {
				fmt.Println("✅ Todo berhasil diperbarui\n")
			}

		case "6":
			fmt.Println("👋 Keluar dari aplikasi. Sampai nanti bro!")
			return

		default:
			fmt.Println("❌ Pilihan tidak valid\n")
		}
	}
}
