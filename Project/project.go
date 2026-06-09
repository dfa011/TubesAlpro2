package main
import "fmt"

type Mood struct {
	idMood int
	tanggal string
	Suasana int
	deskripsi string
}

type Task struct {
	idTask int
	nama string
	durasi int
}

func moodManager (menuUtama int) {
	var moods []Mood
	var pilihan int
	for {
		fmt.Println("\n======================================")
		fmt.Println("Menu Suasana Hati (mood):")
		fmt.Println("1. Tambahkan Mood")
		fmt.Println("2. Ubah Mood")
		fmt.Println("3. Hapus Mood")
		fmt.Println("4. Lihat Semua Mood kamu")
		fmt.Println("5. Keluar")
		fmt.Println("======================================")
		fmt.Print("Pilih Nomor: ")
		fmt.Scanln(&pilihan)

		switch pilihan {
		case 1:
			var tanggal string
			var suasana int
			var deskripsi string

			idMood := len(moods) + 1
			fmt.Print("Masukkan Tanggal (DD-MM-YYYY): ")
			fmt.Scanln(&tanggal)
			fmt.Print("Masukkan Skala Suasana Hati (1-10): ")
			fmt.Scanln(&suasana)
			fmt.Print("Masukkan Deskripsi Singkat: ")
			fmt.Scanln(&deskripsi)

			moods = append(moods, Mood{idMood,tanggal, suasana, deskripsi})
			fmt.Println("Mood berhasil ditambahkan!")

		case 2:
			var idMood int

			fmt.Print("Masukkan ID_Mood yang Ingin Diubah: ")
			fmt.Scanln(&idMood)

			idx := -1
			for i, t := range moods {
				if t.idMood == idMood {
					idx = i
					break
				}
			}

			if idx >= 0 && idx < len(moods) {
				var tanggal string
				var suasana int
				var deskripsi string

				fmt.Print("Masukkan Tanggal Baru (DD-MM-YYYY): ")
				fmt.Scanln(&tanggal)
				fmt.Print("Masukkan Skala Suasana Hati Baru (1-10): ")
				fmt.Scanln(&suasana)
				fmt.Print("Masukkan Deskripsi Singkat Baru: ")
				fmt.Scanln(&deskripsi)
				moods[idx] = Mood{idMood,tanggal, suasana, deskripsi}
				fmt.Println("Mood berhasil diubah!")
			} else {
				fmt.Println("Mood tidak ditemukan!")
			}

		case 3:
			var idMood int
			fmt.Print("Masukkan ID_Mood Mood yang Ingin Dihapus: ")
			fmt.Scanln(&idMood)

			idx := -1
			for i, t := range moods {
				if t.idMood == idMood {
					idx = i
					break
				}
			}

			if idx >= 0 && idx < len(moods) {
				moods = append(moods[:idx], moods[idx+1:]...)
				fmt.Println("Mood berhasil dihapus!")
			} else {
				fmt.Println("Indeks tidak valid!")
			}

		case 4:
			fmt.Println("Daftar Mood Kamu:")
			for i, t := range moods {
				fmt.Printf("%d. ID_%d | %s -> Suasana: %d | Deskripsi: %s\n", i+1, t.idMood, t.tanggal, t.Suasana, t.deskripsi)
			}

		case 5:
			fmt.Println("Keluar dari program.")
			return

		default:
			fmt.Println("Pilihan tidak valid, silahkan coba lagi.")

		}
	}

}

func taskManager (menuUtama int) {
	var tasks []Task
	var pilihan int

	for {
		fmt.Println("\n======================================")
		fmt.Println("Menu Tugas:")
		fmt.Println("1. Tambahkan Tugas")
		fmt.Println("2. Ubah Tugas")
		fmt.Println("3. Hapus Tugas")
		fmt.Println("4. Lihat Semua Tugas")
		fmt.Println("5. Keluar")
		fmt.Println("======================================")
		fmt.Print("Pilih Nomor: ")
		fmt.Scanln(&pilihan)

		switch pilihan {
		case 1:
			var nama string
			var durasi int

			fmt.Print("Masukkan Nama Tugas: ")
			fmt.Scanln(&nama)
			fmt.Print("Masukkan Durasi Tugas (Menit): ")
			fmt.Scanln(&durasi)
			idTask := len(tasks) + 1
			
			tasks = append(tasks, Task{idTask,nama,durasi})
			fmt.Println("Tugas berhasil ditambahkan!")

		case 2:
			var idTugas int

			fmt.Print("Masukkan ID_Tugas yang Ingin Diubah: ")
			fmt.Scanln(&idTugas)

			idx := -1
			for i, t := range tasks {
				if t.idTask == idTugas {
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
				idTask := tasks[idx].idTask
				tasks[idx] = Task{idTask,nama,durasi}
				fmt.Println("Tugas berhasil diubah!")
			} else {
				fmt.Println("Tugas tidak ditemukan!")
			}

		case 3:
			var idTugas int
			fmt.Print("Masukkan ID_Tugas Tugas yang Ingin Dihapus: ")
			fmt.Scanln(&idTugas)

			idx := -1
			for i, t := range tasks {
				if t.idTask == idTugas {
					idx = i
					break
				}
			}
			
			if idx >= 0 && idx < len(tasks) {
				tasks = append(tasks[:idx], tasks[idx+1:]...)
				fmt.Println("Tugas berhasil dihapus!")
			} else {
				fmt.Println("Indeks tidak valid!")
			}

		case 4:
			fmt.Println("Daftar Tugas:")
			for i, t := range tasks {
				fmt.Printf("%d. ID_%d | %s -> Durasi: %d menit\n", i+1, t.idTask, t.nama, t.durasi)
			}

		case 5:
			fmt.Println("Keluar dari program.")
			return

		default:
			fmt.Println("Pilihan tidak valid, silahkan coba lagi.")
		}
	}
}


func main() {
	var menuUtama int
	for {
		fmt.Println("\n======================================")
		fmt.Println("      Selamat Datang di MindFlow")
		fmt.Println("======================================")
		fmt.Println("Menu Utama:")
		fmt.Println("1. Menejemen Tugas")
		fmt.Println("2. Jurnal Suasana Hati (Mood)")
		fmt.Println("3. Statistik Tugas dan Mood")
		fmt.Println("4. Keluar")
		fmt.Println("======================================")
		fmt.Print("Pilih Nomor: ")
		fmt.Scanln(&menuUtama)

		switch menuUtama {
		case 1:
			taskManager(menuUtama)
		case 2:
			moodManager(menuUtama)
		case 3:
			fmt.Println("Fitur Statistik Tugas dan Mood masih dalam pengembangan. Harap tunggu update selanjutnya!")
		case 4:
			fmt.Println("Keluar dari program.")
			return
		default:
			fmt.Println("Pilihan tidak valid, silakan coba lagi.")
		}

	}
}
