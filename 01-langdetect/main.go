package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// представляет профиль языка
type Profile struct {
	Name      string
	Bigrams   []string
	BigramPos map[string]int
}

//  хранит все профили языков
type LanguageProfiles struct {
	Profiles []Profile
}

// нормализует слово
func normalizeWord(word string) string {
	word = strings.ToLower(word)
	word = strings.TrimFunc(word, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return word
}

// возвращает биграммы слова
func getBigrams(word string) []string {
	if word == "" {
		return nil
	}
	
	wordWithMarkers := "_" + word + "_"
	runes := []rune(wordWithMarkers)
	
	if len(runes) < 2 {
		return nil
	}
	
	bigrams := make([]string, 0, len(runes)-1)
	for i := 0; i < len(runes)-1; i++ {
		bigram := string(runes[i]) + string(runes[i+1])
		bigrams = append(bigrams, bigram)
	}
	
	return bigrams
}

// строит профиль языка
func buildLanguageProfile(dirPath, langName string) Profile {
	bigramCounts := make(map[string]int)
	
	// Обходим все файлы в директории
	filepath.WalkDir(dirPath, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		
		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()
		
		scanner := bufio.NewScanner(file)
		scanner.Split(bufio.ScanWords)
		
		for scanner.Scan() {
			word := scanner.Text()
			normalized := normalizeWord(word)
			if normalized == "" {
				continue
			}
			
			bigrams := getBigrams(normalized)
			for _, bigram := range bigrams {
				bigramCounts[bigram]++
			}
		}
		return nil
	})
	
	//создание и спортировка список биграмм
	bigramList := make([]string, 0, len(bigramCounts))
	for bigram := range bigramCounts {
		bigramList = append(bigramList, bigram)
	}
	
	sort.Slice(bigramList, func(i, j int) bool {
		if bigramCounts[bigramList[i]] == bigramCounts[bigramList[j]] {
			return bigramList[i] < bigramList[j]
		}
		return bigramCounts[bigramList[i]] > bigramCounts[bigramList[j]]
	})
	
	// создание карт позиций
	bigramPos := make(map[string]int)
	for pos, bigram := range bigramList {
		bigramPos[bigram] = pos
	}
	
	return Profile{
		Name:      langName,
		Bigrams:   bigramList,
		BigramPos: bigramPos,
	}
}

//  сохраняет профили в файл
func saveProfiles(profiles LanguageProfiles, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()
	
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(profiles)
}

//  загружает профили из файла
func loadProfiles(filePath string) (LanguageProfiles, error) {
	var profiles LanguageProfiles
	
	file, err := os.Open(filePath)
	if err != nil {
		return profiles, err
	}
	defer file.Close()
	
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&profiles)
	
	// Восстанавливаем карты позиций
	for i := range profiles.Profiles {
		profile := &profiles.Profiles[i]
		profile.BigramPos = make(map[string]int)
		for pos, bigram := range profile.Bigrams {
			profile.BigramPos[bigram] = pos
		}
	}
	
	return profiles, err
}

//строит профиль текста
func buildTextProfile(text string) Profile {
	scanner := bufio.NewScanner(strings.NewReader(text))
	scanner.Split(bufio.ScanWords)
	
	bigramCounts := make(map[string]int)
	
	for scanner.Scan() {
		word := scanner.Text()
		normalized := normalizeWord(word)
		if normalized == "" {
			continue
		}
		
		bigrams := getBigrams(normalized)
		for _, bigram := range bigrams {
			bigramCounts[bigram]++
		}
	}
	
	bigramList := make([]string, 0, len(bigramCounts))
	for bigram := range bigramCounts {
		bigramList = append(bigramList, bigram)
	}
	
	sort.Slice(bigramList, func(i, j int) bool {
		if bigramCounts[bigramList[i]] == bigramCounts[bigramList[j]] {
			return bigramList[i] < bigramList[j]
		}
		return bigramCounts[bigramList[i]] > bigramCounts[bigramList[j]]
	})
	
	bigramPos := make(map[string]int)
	for pos, bigram := range bigramList {
		bigramPos[bigram] = pos
	}
	
	return Profile{
		Name:      "text",
		Bigrams:   bigramList,
		BigramPos: bigramPos,
	}
}

// вычисляет метрику смещения
func calculateDistance(langProfile, textProfile Profile) int {
	distance := 0
	
	for _, bigram := range textProfile.Bigrams {
		textPos := textProfile.BigramPos[bigram]
		langPos, exists := langProfile.BigramPos[bigram]
		
		if !exists {
			langPos = 1000
		}
		
		diff := langPos - textPos
		if diff < 0 {
			diff = -diff
		}
		distance += diff
	}
	
	return distance
}

func main() {
	profileFile := flag.String("profile", "", "Файл профилей")
	trainDir := flag.String("train", "", "Директория для обучения")
	verbose := flag.Bool("verbose", false, "Подробный вывод")
	flag.Parse()
	
	// Режим обучения
	if *trainDir != "" && *profileFile != "" {
		fmt.Printf("Построение профилей из: %s\n", *trainDir)
		
		var profiles LanguageProfiles
		
		entries, err := os.ReadDir(*trainDir)
		if err != nil {
			fmt.Printf("Ошибка: %v\n", err)
			os.Exit(1)
		}
		
		for _, entry := range entries {
			if entry.IsDir() {
				langName := entry.Name()
				langDir := filepath.Join(*trainDir, langName)
				
				fmt.Printf("Обработка: %s\n", langName)
				profile := buildLanguageProfile(langDir, langName)
				profiles.Profiles = append(profiles.Profiles, profile)
			}
		}
		
		err = saveProfiles(profiles, *profileFile)
		if err != nil {
			fmt.Printf("Ошибка сохранения: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Printf("Профили сохранены в: %s\n", *profileFile)
		return
	}
	
	// определение языка
	if *profileFile != "" {
		profiles, err := loadProfiles(*profileFile)
		if err != nil {
			fmt.Printf("Ошибка загрузки: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Println("Введите текст (Ctrl+D для завершения):")
		reader := bufio.NewReader(os.Stdin)
		var textBuilder strings.Builder
		
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					break
				}
				fmt.Printf("Ошибка чтения: %v\n", err)
				break
			}
			textBuilder.WriteString(line)
		}
		
		text := textBuilder.String()
		if text == "" {
			fmt.Println("Нет текста для анализа")
			return
		}
		
		textProfile := buildTextProfile(text)
		
		type Result struct {
			Lang     string
			Distance int
		}
		
		var results []Result
		for _, langProfile := range profiles.Profiles {
			distance := calculateDistance(langProfile, textProfile)
			results = append(results, Result{Lang: langProfile.Name, Distance: distance})
		}
		
		sort.Slice(results, func(i, j int) bool {
			return results[i].Distance < results[j].Distance
		})
		
		if *verbose {
			fmt.Println("\nРезультаты:")
			for _, res := range results {
				fmt.Printf("%s: %d\n", res.Lang, res.Distance)
			}
		}
		
		fmt.Printf("\nНаиболее вероятный язык: %s (%d)\n", results[0].Lang, results[0].Distance)
		return
	}
	
	fmt.Println("Использование:")
	fmt.Println("  Обучение: langdetect -profile <file> -train <dir>")
	fmt.Println("  Определение: langdetect -profile <file> [-verbose]")
}