package main

import "fmt"

func main() {
    // Простой выбор по значению
    day := "среда"
    
    switch day {
    case "понедельник":
        fmt.Println("Начало недели")
    case "среда":
        fmt.Println("Середина недели") // Выведет это
    case "пятница":
        fmt.Println("Конец недели")
    default:
        fmt.Println("Другой день")
    }

    // Switch с несколькими значениями
    num := 3
    switch num {
    case 1, 3, 5:
        fmt.Println("Нечетное число") // Выведет это
    case 2, 4, 6:
        fmt.Println("Четное число")
    }

    // Switch без выражения (как альтернатива if-else)
    score := 85
    switch {
    case score >= 90:
        fmt.Println("Отлично")
    case score >= 70:
        fmt.Println("Хорошо") // Выведет это
    default:
        fmt.Println("Удовлетворительно")
    }

    // Использование fallthrough
    value := 42
    switch value {
    case 42:
        fmt.Println("Ответ на все вопросы")
        fallthrough // Переход к следующему case
    case 100:
        fmt.Println("Но не предел мечтаний") // Также выполнится
    }

    // Switch с проверкой типа
    var data interface{} = "hello"
    switch data.(type) {
    case int:
        fmt.Println("Это число")
    case string:
        fmt.Println("Это строка") // Выведет это
    default:
        fmt.Println("Неизвестный тип")
    }
}