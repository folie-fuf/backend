go build -o langdetect

echo "hello world programming computer science" > test_data/english/text1.txt
echo "the quick brown fox jumps over the lazy dog" > test_data/english/text2.txt

echo "привет мир программирование компьютер наука" > test_data/russian/text1.txt
echo "быстрая коричневая лиса прыгает через ленивую собаку" > test_data/russian/text2.txt

./langdetect -profile profiles.json -train test_data

echo "hello computer" | ./langdetect -profile profiles.json

echo "гойда" | ./langdetect -profile profiles.json