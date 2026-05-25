switch pilihan {
	
	case 1:
		fmt.Print("Masukkan Nama Tugas: ")
		fmt.Scanln(&task.nama)
		fmt.Print("Masukkan Durasi Tugas (Menit): ")
		fmt.Scanln(&task.durasi)
		fmt.Print("Masukkan Prioritas Tugas (Skala 1-5): ")
		fmt.Scanln(&task.prioritas)
		task = append (task, Task{task.nama, task.durasi, task.prioritas})
		fmt.Println("Tugas berhasil ditambahkan!")

	case 2:
		fmt.Print("Masukkan Nama Tugas yang Ingin Diubah: ")
		var namaTugas string
		fmt.Scanln(&namaTugas)
		var idx int
		for i, t := range task {
			if t.nama == namaTugas {
				idx = i
				break
			}
		}
		if idx >= 0 && idx < len(task) {
			fmt.Print("Masukkan Nama Tugas Baru: ")
			fmt.Scanln(&task.nama)
			fmt.Print("Masukkan Durasi Tugas Baru (Menit): ")
			fmt.Scanln(&task.durasi)
			fmt.Print("Masukkan Prioritas Tugas Baru (Skala 1-5): ")
			fmt.Scanln(&task.prioritas)
			task[idx] = Task{task.nama, task.durasi, task.prioritas}
			fmt.Println("Tugas berhasil diubah!")
		} else {
			fmt.Println("Tugas tidak ditemukan!")
		}

	case 3:
		var idx int
		fmt.Print("Masukkan Indeks Tugas yang Ingin Dihapus: ")
		fmt.Scanln(&idx)
		if idx >= 0 && idx < len(task) {
			task = append(task[:idx], task[idx+1:]...)
			fmt.Println("Tugas berhasil dihapus!")
		} else {
			fmt.Println("Indeks tidak valid!")
		}
	
	case 4:
		fmt.Println("Daftar Tugas:")
		for i, t := range task {
			fmt.Printf("%d. %s - Durasi: %d menit, Prioritas: %d\n", i+1, t.nama, t.durasi, t.prioritas)
		}

	case 5:
		fmt.Println("Keluar dari program.")
		return
	
	default:
		fmt.Println("Pilihan tidak valid, silakan coba lagi.")
	}