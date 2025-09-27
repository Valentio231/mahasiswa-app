package main

import (
    "bufio"
    "fmt"
    "mahasiswa-app/models"
    "mahasiswa-app/services"
    "os"
    "strconv"
    "strings"
)

func main() {
    reader := bufio.NewReader(os.Stdin)

    for {
        fmt.Println("\n===== Aplikasi Manajemen Data Mahasiswa =====")
        fmt.Println("1. Tambah Mahasiswa")
        fmt.Println("2. Lihat Daftar Mahasiswa")
        fmt.Println("3. Hapus Mahasiswa")
        fmt.Println("4. Keluar")
        fmt.Print("Pilih menu: ")

        pilihan, _ := reader.ReadString('\n')
        pilihan = strings.TrimSpace(pilihan)

        switch pilihan {
        case "1":
            tambahMahasiswa(reader)
        case "2":
            services.TampilMahasiswa()
        case "3":
            hapusMahasiswa(reader)
        case "4":
            fmt.Println("👋 Keluar dari aplikasi...")
            return
        default:
            fmt.Println("❌ Pilihan tidak valid, coba lagi.")
        }
    }
}

func tambahMahasiswa(reader *bufio.Reader) {
    fmt.Print("Masukkan Nama: ")
    nama, _ := reader.ReadString('\n')
    nama = strings.TrimSpace(nama)

    fmt.Print("Masukkan NIM: ")
    nim, _ := reader.ReadString('\n')
    nim = strings.TrimSpace(nim)

    fmt.Print("Masukkan Umur: ")
    umurStr, _ := reader.ReadString('\n')
    umurStr = strings.TrimSpace(umurStr)
    umur, _ := strconv.Atoi(umurStr)

    fmt.Print("Masukkan Jurusan: ")
    jurusan, _ := reader.ReadString('\n')
    jurusan = strings.TrimSpace(jurusan)

    m := models.Mahasiswa{
        Nama:    nama,
        NIM:     nim,
        Umur:    umur,
        Jurusan: jurusan,
    }

    services.TambahMahasiswa(m)
}

func hapusMahasiswa(reader *bufio.Reader) {
    fmt.Print("Masukkan nomor mahasiswa yang ingin dihapus: ")
    indexStr, _ := reader.ReadString('\n')
    indexStr = strings.TrimSpace(indexStr)
    index, err := strconv.Atoi(indexStr)
    if err != nil {
        fmt.Println("❌ Input tidak valid!")
        return
    }

    services.HapusMahasiswa(index - 1)
}
