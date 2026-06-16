package main
import ("fmt"
"strconv")

type Mood struct {
	idMood int
	tanggal string
	Suasana int
	deskripsi string
}

type Task struct {
	idTask int
	tanggal string
	nama string
	durasi int
	prioritas int
	selesai bool
}

var tasks []Task
var moods []Mood

func moodManager (menuUtama int) {
	
	var pilihan int
	for {
		fmt.Println("\n======================================")
		fmt.Println("Menu Suasana Hati (mood):")
		fmt.Println("1. Tambahkan Mood")
		fmt.Println("2. Ubah Mood")
		fmt.Println("3. Hapus Mood")
		fmt.Println("4. Lihat Semua Mood kamu")
		fmt.Println("5. Cari Mood")
		fmt.Println("6. Keluar")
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
			var pilihCari int
			fmt.Println("Cari Mood Berdasarkan:")
			fmt.Println("1. ID_Mood")
			fmt.Println("2. Tanggal")
			fmt.Println("3. Keluar")
			fmt.Print("Pilih Nomor: ")
			fmt.Scanln(&pilihCari)
			if pilihCari == 1 {
				var keyword int
				fmt.Print("Masukkan ID_Mood yang Ingin Dicari: ")
				fmt.Scanln(&keyword)
				idx := BinarySearchMood(moods, keyword)
				if idx >= 0 && idx < len(moods) {
					t := moods[idx]
					fmt.Printf("Mood Ditemukan: ID_%d | %s -> Suasana: %d | Deskripsi: %s\n", t.idMood, t.tanggal, t.Suasana, t.deskripsi)
				} else {
					fmt.Println("Mood tidak ditemukan!")
				}
			} else if pilihCari == 2 {
				var keyword string
				fmt.Print("Masukkan Tanggal yang Ingin Dicari (DD-MM-YYYY): ")
				fmt.Scanln(&keyword)
				idx := SeqSearchMood_2(moods, keyword)
				if idx >= 0 && idx < len(moods) {
					t := moods[idx]
					fmt.Printf("Mood Ditemukan: ID_%d | %s -> Suasana: %d | Deskripsi: %s\n", t.idMood, t.tanggal, t.Suasana, t.deskripsi)
				} else {
					fmt.Println("Mood tidak ditemukan!")
				}
			}else if pilihCari==3{
				return
			}

		case 6:
			fmt.Println("Keluar dari program.")
			return

		default:
			fmt.Println("Pilihan tidak valid, silahkan coba lagi.")

		}
	}

}

func taskManager (menuUtama int) {
	var pilihan int

	for {
		fmt.Println("\n======================================")
		fmt.Println("Menu Tugas:")
		fmt.Println("1. Tambahkan Tugas")
		fmt.Println("2. Ubah Tugas")
		fmt.Println("3. Hapus Tugas")
		fmt.Println("4. Lihat Semua Tugas")
		fmt.Println("5. Cari Tugas")
		fmt.Println("6. Lihat Prioritas")
		fmt.Println("7. Keluar")
		fmt.Println("======================================")
		fmt.Print("Pilih Nomor: ")
		fmt.Scanln(&pilihan)

		switch pilihan {
		case 1:
			var nama, tanggal string
			var durasi, prioritas int
			var selesai bool = false
			
			idTask := len(tasks) + 1
			fmt.Print("Masukkan Tanggal (DD-MM-YYYY): ")
			fmt.Scanln(&tanggal)
			fmt.Print("Masukkan Nama Tugas: ")
			fmt.Scanln(&nama)
			fmt.Print("Masukkan Durasi Tugas (Menit): ")
			fmt.Scanln(&durasi)
			fmt.Print("Masukkan Prioritas Tugas (1-5): ")
			fmt.Scanln(&prioritas)
			fmt.Print("Status Tugas Dikerjakan(true/false): ")
			fmt.Scanln(&selesai)

			tasks = append(tasks, Task{idTask,tanggal,nama,durasi,prioritas,selesai})
			fmt.Println("Tugas berhasil ditambahkan!")

		case 2:
			var idTugas int
			var selesai bool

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
				var durasi,prioritas int
				var tanggal string

				fmt.Print("Masukkan Tanggal Baru (DD-MM-YYYY): ")
				fmt.Scanln(&tanggal)
				fmt.Print("Masukkan Nama Tugas Baru: ")
				fmt.Scanln(&nama)
				fmt.Print("Masukkan Durasi Tugas Baru (Menit): ")
				fmt.Scanln(&durasi)
				fmt.Print("Masukkan Prioritas Tugas (1-5): ")
				fmt.Scanln(&prioritas)
				fmt.Print("Status Tugas Dikerjakan(true/false):")
				fmt.Scanln(&selesai)
				idTask := tasks[idx].idTask
				tasks[idx] = Task{idTask,tanggal,nama,durasi,prioritas,selesai}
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
			fmt.Println("Daftar Tugas: ")

			for i, t := range tasks {
				fmt.Printf("%d. ID_%d | Tanggal: %s | %s -> Durasi: %d menit | Prioritas: %d |Status: %t\n", i+1, t.idTask, t.tanggal, t.nama, t.durasi,t.prioritas, t.selesai)
			}

		case 5:
			var pilihCari int

			fmt.Println("Cari Tugas Berdasarkan:")
			fmt.Println("1. ID_Tugas")
			fmt.Println("2. Nama Tugas")
			fmt.Println("3. Keluar")
			fmt.Print("Pilih Nomor: ")

			fmt.Scanln(&pilihCari)
			if pilihCari == 1 {
				var keyword int
				fmt.Print("Masukkan ID_Tugas yang Ingin Dicari: ")
				fmt.Scanln(&keyword)

				idx := BinarySearchTask(tasks, keyword)

				if idx >= 0 && idx < len(tasks) {
					t := tasks[idx]
					fmt.Printf("%d. ID_%d | %s -> Durasi: %d menit | Status: %t\n", idx+1, t.idTask, t.nama, t.durasi, t.selesai)
				} else {
					fmt.Println("Tugas tidak ditemukan!")
				}
			}
			if pilihCari == 2 {
				var keyword string
				fmt.Print("Masukkan Nama Tugas yang Ingin Dicari: ")
				fmt.Scanln(&keyword)
			idx := SeqSearchTask(tasks, keyword)
			if idx >= 0 && idx < len(tasks) {
				t := tasks[idx]
				fmt.Printf("%d. ID_%d | %s -> Durasi: %d menit | Status: %t\n", idx+1, t.idTask, t.nama, t.durasi, t.selesai)
			
			} else {
				fmt.Println("Tugas tidak ditemukan!")
			}

			if pilihCari == 3 {
				return
			}

		}

		case 6:
			fmt.Println("Tugas Berdasarkan Prioritas:")
			
			selectionSort(tasks)
			for i, t := range tasks {
				fmt.Printf("%d. ID_%d | Tanggal: %s | %s -> Durasi: %d menit | Prioritas: %d |Status: %t\n", i+1, t.idTask, t.tanggal, t.nama, t.durasi,t.prioritas, t.selesai)
			}
		

				
		case 7:
			fmt.Println("Keluar dari program.")
			return

		default:
			fmt.Println("Pilihan tidak valid, silahkan coba lagi.")
		}
	}
}


func sortTask(tasks []Task) {
	n:= len(tasks)
	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if tasks[j].tanggal < tasks[minIdx].tanggal {
				minIdx = j
			}
		}
		tasks[i], tasks[minIdx] = tasks[minIdx], tasks[i]
	}
}

func sortMood(moods []Mood) {
	n:= len(moods)
	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if moods[j].tanggal < moods[minIdx].tanggal {
				minIdx = j
			}
		}
		moods[i], moods[minIdx] = moods[minIdx], moods[i]
	}
}

func statistik(tasks []Task, moods []Mood) {
    sortTask(tasks)
    sortMood(moods)

    if len(tasks) == 0 {
        fmt.Println("Belum ada data tugas")
        return
    }

    tanggalTerakhir := tasks[len(tasks)-1].tanggal
    batasAwal := TanggalMundur(tanggalTerakhir, 7)

    hasiloutput(tasks, moods, batasAwal, tanggalTerakhir)
}

func TanggalMundur(tanggal string, hari int) string {
    hariStr := tanggal[0:2]
    hariInt, _ := strconv.Atoi(hariStr)
    
    hasilHari := hariInt - hari
    
    if hasilHari <= 0 {
        return "01" + tanggal[2:] 
    }
    
    hasilStr := strconv.Itoa(hasilHari)
    
    if len(hasilStr) == 1 {
        hasilStr = "0" + hasilStr
    }
    
    return hasilStr + tanggal[2:]
}

func hasiloutput(tasks []Task, moods []Mood, awal string, akhir string) {
    var totalMood, countMood int
    var totalTask, doneTask int

    for _, m := range moods {
        if m.tanggal >= awal && m.tanggal <= akhir {
            totalMood += m.Suasana
            countMood++
        }
    }

    for _, t := range tasks {
        if t.tanggal >= awal && t.tanggal <= akhir {
            totalTask++
            if t.selesai == true {
                doneTask++
            }
        }
    }

    fmt.Println("\n--- LAPORAN STATISTIK 7 HARI ---")
    if countMood > 0 {
        fmt.Printf("Rata-rata Mood: %.2f / 10\n", float64(totalMood)/float64(countMood))
    } else {
        fmt.Println("Rata-rata Mood: Tidak ada data")
    }

    if totalTask > 0 {
        persentase := (float64(doneTask) / float64(totalTask)) * 100
        fmt.Printf("Persentase Tugas Selesai: %.2f%%\n", persentase)
    } else {
        fmt.Println("Persentase Tugas: Tidak ada data")
    }
}

func BinarySearchTask(tasks []Task , keyword int) int {
	
    kr := 0
    kn := len(tasks) - 1

    for kr <= kn {
        mid := (kr + kn) / 2
        if keyword > tasks[mid].idTask {
            kr = mid + 1
        } else if keyword < tasks[mid].idTask {
            kn = mid - 1
        } else {
            return mid
        }
    }
    return -1
}

func SeqSearchTask(tasks []Task, keyword string) int {
    var found int = -1
    var j int = 0
    var n int = len(tasks)
    for j < n && found == -1 {
        if tasks[j].nama == keyword {
            found = j
        }
        j = j + 1
    }
    return found
}

func BinarySearchMood(moods []Mood , keyword int) int {
	
    kr := 0
    kn := len(moods) - 1

    for kr <= kn {
        mid := (kr + kn) / 2
        if keyword > moods[mid].idMood {
            kr = mid + 1
        } else if keyword < moods[mid].idMood {
            kn = mid - 1
        } else {
            return mid
        }
    }
    return -1
}

func SeqSearchMood_2(moods []Mood, keyword string) int {
    var found int = -1
    var j int = 0
    var n int = len(moods)
    for j < n && found == -1 {
        if moods[j].tanggal == keyword {
            found = j
        }
        j = j + 1
    }
    return found
}

func selectionSort(tasksList []Task) {
    n := len(tasksList)
    for i := 0; i < n-1; i++ {
        maxIdx := i
        for j := i + 1; j < n; j++ {
            if tasksList[j].prioritas < tasksList[maxIdx].prioritas {
                maxIdx = j
            }
		}
        tasksList[i], tasksList[maxIdx] = tasksList[maxIdx], tasksList[i]
    }
}

		
	
	


func main() {
	var menuUtama int
	for {
		fmt.Println("\n======================================")
		fmt.Println("      Selamat Datang di MindFlow")
		fmt.Println("======================================")
		fmt.Println("Menu Utama:")
		fmt.Println("1. Manajemen Tugas")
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
			statistik(tasks,moods)
		case 4:
			fmt.Println("Keluar dari program.")
			return
		default:
			fmt.Println("Pilihan tidak valid, silakan coba lagi.")
		}

	}
}
