package main
import "fmt"

type Mood struct {
	tanggal string
	skor int
	deskripsi string
}

type Task struct {
	nama string
	durasi int
}


func main() {
	var tasks []Task
	var pilihan int

	for {
		fmt.Println("\nMenu:")
		fmt.Println("1. Tambah Tugas")
		fmt.Println("2. Ubah Tugas")
		fmt.Println("3. Hapus Tugas")
		fmt.Println("4. Lihat Semua Tugas")
		fmt.Println("5. Keluar")
		fmt.Print("Pilih: ")
		fmt.Scanln(&pilihan)

		switch pilihan {
		case 1:
			var nama string
			var durasi int

			fmt.Print("Masukkan Nama Tugas: ")
			fmt.Scanln(&nama)
			fmt.Print("Masukkan Durasi Tugas (Menit): ")
			fmt.Scanln(&durasi)
			
			tasks = append(tasks, Task{nama, durasi})
			fmt.Println("Tugas berhasil ditambahkan!")

		case 2:
			fmt.Print("Masukkan Tugas yang Ingin Diubah: ")
			var namaTugas string
			fmt.Scanln(&namaTugas)
			idx := -1
			for i, t := range tasks {
				if t.nama == namaTugas {
					idx = i
					break
				}
			}
			if idx >= 0 && idx < len(tasks) {
				var nama string
				var durasi int
				fmt.Print("Masukkan Nama Tugas Baru: ")
				fmt.Scanln(&nama)
				fmt.Print("Masukkan Durasi Tugas Baru (Menit): ")
				fmt.Scanln(&durasi)
				tasks[idx] = Task{nama, durasi}
				fmt.Println("Tugas berhasil diubah!")
			} else {
				fmt.Println("Tugas tidak ditemukan!")
			}

		case 3:
			var idx int
			fmt.Print("Masukkan Indeks Tugas yang Ingin Dihapus: ")
			fmt.Scanln(&idx)
			if idx >= 0 && idx < len(tasks) {
				tasks = append(tasks[:idx], tasks[idx+1:]...)
				fmt.Println("Tugas berhasil dihapus!")
			} else {
				fmt.Println("Indeks tidak valid!")
			}

		case 4:
			fmt.Println("Daftar Tugas:")
			for i, t := range tasks {
				fmt.Printf("%d. %s -> Durasi: %d menit", i+1, t.nama, t.durasi)
			}

		case 5:
			fmt.Println("Keluar dari program.")
			return

		default:
			fmt.Println("Pilihan tidak valid, silakan coba lagi.")
		}
	}
}
