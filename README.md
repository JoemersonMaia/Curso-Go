# 🐹 Curso de Go — Do Hello World às Goroutines

Repositório com tudo o que programei durante um **curso de Go**: 14 módulos de aulas, 45 exercícios e um desafio final com programação concorrente. São **82 programas em Go**, do primeiro `Hello, World` até workers, canais e `sync.WaitGroup`.

---

## 📑 Sumário

- [Sobre o projeto](#-sobre-o-projeto)
- [O que eu aprendi](#-o-que-eu-aprendi)
- [Destaques do código](#-destaques-do-código)
- [Exercícios](#-exercícios)
- [Desafio final: o álbum de figurinhas](#-desafio-final-o-álbum-de-figurinhas)
- [Estrutura do repositório](#-estrutura-do-repositório)
- [Como executar](#-como-executar)
- [Conceitos praticados](#-conceitos-praticados)
- [Autor e contato](#-autor-e-contato)
- [Créditos](#-créditos)

---

## 💡 Sobre o projeto

Aprender uma linguagem nova funciona melhor com a mão no código. Por isso, cada aula do curso virou uma pasta com programas pequenos e executáveis, e cada bloco de exercícios virou uma pasta de soluções.

O caminho percorrido vai da sintaxe básica (tipos, variáveis, condicionais e laços) até os recursos que fazem do Go uma linguagem diferente: **structs com composição, interfaces e concorrência com goroutines e canais**.

| Em números | |
|------------|:-:|
| Módulos de aula | 14 |
| Programas das aulas | 36 |
| Exercícios em sala (7 blocos) | 26 |
| Exercícios para casa | 19 |
| Desafio final | 1 |
| **Programas em Go** | **82** |

---

## 🎓 O que eu aprendi

| # | Módulo | O que eu pratiquei | Pasta |
|:-:|--------|--------------------|-------|
| 01 | **Introdução** | Estrutura de um programa, `package main`, `fmt.Println` | `01_intro` |
| 02 | **Tipos** | Booleanos, números (divisão inteira × decimal, módulo `%`) e strings (literais com crase, `len`, indexação) | `02_tipos` |
| 03 | **Variáveis** | `var`, valores zero, declaração múltipla, declaração curta `:=` e entrada de dados com `fmt.Scanf` | `03_variaveis` |
| 04 | **If / else** | `if`, `else` e `else if` | `04_if_else` |
| 05 | **Switch** | `switch` com `case` e `default` | `05_switch` |
| 06 | **For** | Laço completo, `for` com condição, `range` sobre strings, `break` e `continue` | `06_for` |
| 07 | **Arrays** | Tamanho fixo, fatiamento `y[0:2]` e soma com `range` | `07_arrays` |
| 08 | **Fatias (slices)** | Fatia de um array, `append`, `len` e leitura de notas com `strconv.ParseFloat` | `08_fatias` |
| 09 | **Mapas** | `make`, literais, idioma `valor, ok := mapa[chave]` e mapas de fatias | `09_mapas` |
| 10 | **Funções** | Funções, variádicas, recursão, `defer`, `panic` e `recover`, ponteiros | `10_funcoes` |
| 11 | **Tipos próprios** | `type Altura float64`, conversões explícitas, IMC e Celsius → Fahrenheit | `11_tipos` |
| 12 | **Structs** | Structs, métodos, receptores por valor e por ponteiro, composição (embedding) | `12_struct` |
| 13 | **Interfaces** | Interfaces pequenas, polimorfismo e um mini RPG de combate | `13_interfaces` |
| 14 | **Goroutines** | `go`, canais, `select` com *timeout*, canais com buffer e `sync.WaitGroup` | `14_goroutines` |

---

## ✨ Destaques do código

### Defer: executa na saída, em ordem inversa
```go
func main() {
	defer ultima()
	defer primeira()
	segunda()
}
// saída: segunda → primeira → ultima
```

### Panic e recover
```go
func validaentrada() float64 {
	defer func() {
		txt := recover()
		fmt.Println(txt)
	}()
	// ...
	if err != nil {
		panic("entrada invalida")
	}
	return num
}
```

### Composição com structs
```go
type IOS struct {
	Smartphone
	os string
}

type Android struct {
	Smartphone
	OS string
}
```
`IOS` e `Android` herdam os campos e os métodos (`ligar`, `desligar`) de `Smartphone`, e ainda ganham os seus próprios.

### Interfaces: um mini RPG de combate
```go
type Atacante interface { CalcForcaAtaque() int }
type Defensor interface { CalcForcaDefesa() int }

type Lutador interface {
	CalcForcaDefesa() int
	CalcForcaAtaque() int
}

func CalculoDano(a Atacante, d Defensor) int {
	return a.CalcForcaAtaque() - d.CalcForcaDefesa()
}
```
`Jogador` e `Criatura` implementam as mesmas interfaces de maneiras diferentes, e a mesma função calcula o dano entre qualquer par de lutadores.

### Select com timeout
```go
select {
case msg1 := <-c1:
	log.Println("Canal 1:", msg1)
case msg2 := <-c2:
	log.Println("Canal 2:", msg2)
case <-time.After(time.Second * 2):
	fmt.Println("Tempo esgotado")
	return
}
```

### Canais com buffer e WaitGroup
Dois produtores (`pinger` e `ponger`) enviam mensagens para um canal com buffer de 50 posições, enquanto um consumidor (`printer`) lê tudo com `range`. O `sync.WaitGroup` espera os produtores terminarem, o canal é fechado com `close` e só então o programa espera o consumidor.

---

## 📝 Exercícios

### Exercícios em sala (`exercicio/`)

| Bloco | Tema | O que foi feito |
|:-----:|------|-----------------|
| 01 | Booleanos | Tabela-verdade com `&&` e `\|\|` |
| 02 | Entrada e saída | Saudações, leitura do nome, raiz quadrada com `math.Sqrt` e dobro de um número |
| 03 | Condicionais | Preço de água por tipo, montagem de sorvete, `strings.Contains` e média de notas |
| 04 | Laços | Contador de letras, soma de alturas e soma de valores até uma entrada vazia |
| 05 | Arrays e fatias | Média, mínimo e máximo com `slices.Min` e `slices.Max`, médias de temperaturas e de vendas |
| 06 | Mapas | Preço de sorvete e de lanchonete com tabelas de preços em mapas |
| 07 | Funções | Funções simples, par ou ímpar, variádicas (`soma` e `media`), quadrado e troca de valores (`swap`) por valor e por ponteiro |

### Exercícios para casa (`exercicios_para_casa/`)

19 exercícios que reforçam o conteúdo das aulas:

- **Entrada e saída:** saudação com nome e idade, soma de dois valores, nome completo.
- **Matemática:** potência com `math.Pow`, conversão de segundos para `hh:mm:ss`, par ou ímpar, tabuada.
- **Algoritmos clássicos:** FizzBuzz, número primo, sequência de Fibonacci, fatorial (com recursão e com `math/big`), palíndromo.
- **Coleções:** menor e maior valor de uma fatia, contagem de ocorrências de números e de frases, carrinho de frutas com mapa.

---

## 🏆 Desafio final: o álbum de figurinhas

**Pergunta:** se cada pacote traz 5 figurinhas aleatórias e o álbum tem 550, em média quantos pacotes são necessários para completá-lo?

A solução está em `exercicio/08_desafio/figurinhas/` e reúne praticamente tudo o que o curso ensinou:

| Elemento | Como foi usado |
|----------|----------------|
| `math/rand/v2` | Sorteio das figurinhas de cada pacote |
| Mapas | O álbum guarda quantas vezes cada figurinha apareceu |
| Funções | `GeraPacote`, `Checkpac`, `CompletaAlbum`, `soma` e `media` |
| Goroutines | 10 *workers* simulam álbuns em paralelo |
| Canais com buffer | Os resultados passam por um canal de 1.000 posições |
| `sync.WaitGroup` | Espera os *workers* e o consolidador terminarem |
| `close` + `range` | O consolidador lê o canal até ele ser fechado e calcula a média |

A simulação roda com **1.000.000 de álbuns** divididos entre 10 *workers*, e cada um registra quantos pacotes foram necessários.

Na mesma pasta há também uma versão do problema em Python com NumPy (`main.py`).

---

## 🗂️ Estrutura do repositório

```text
Curso-Go/
├── .vscode/
├── 01_intro/                 # hello.go
├── 02_tipos/                 # bool, numericos, strings
├── 03_variaveis/             # declaracao, declaracao_curta, entrada
├── 04_if_else/               # 01_if, 02_else, 03_if_else
├── 05_switch/
├── 06_for/                   # 01_for_all ... 05_for_break_continue
├── 07_arrays/
├── 08_fatias/                # fatias e notas
├── 09_mapas/                 # declaracao_acesso, outros_mapas
├── 10_funcoes/               # base, variadicas, recursao, defer, panic, ponteiros
├── 11_tipos/
├── 12_struct/                # eletro, smartphone
├── 13_interfaces/
├── 14_goroutines/            # ola, tum_ta, canais, select, buffer
├── exercicio/
│   ├── bloco01/ ... bloco07/
│   └── 08_desafio/figurinhas/
└── exercicios_para_casa/     # 01 a 19
```

---

## 🚀 Como executar

**1. Instalar o Go**

Baixe em [go.dev/dl](https://go.dev/dl/) e confira a instalação:

```bash
go version
```

**2. Clonar o repositório**

```bash
git clone https://github.com/JoemersonMaia/Curso-Go.git
cd Curso-Go
```

**3. Rodar um programa**

Cada programa é um arquivo independente. Basta apontar o caminho dele:

```bash
go run 01_intro/hello.go
go run 10_funcoes/04_defer/main.go
go run 13_interfaces/main.go
go run 14_goroutines/04_select/main.go
go run exercicio/08_desafio/figurinhas/main.go
```

Programas que usam `fmt.Scanf` esperam dados digitados no terminal. Em `02_tum_ta` e `03_canais`, as goroutines rodam em laço até você digitar uma palavra e apertar Enter. O `01_ola` dispara 100.000 goroutines de uma só vez.

---

## 🧠 Conceitos praticados

- **Fundamentos:** tipos básicos, variáveis, valores zero, operadores e entrada de dados.
- **Controle de fluxo:** `if`, `switch`, `for` em todas as formas, `range`, `break` e `continue`.
- **Coleções:** arrays, fatias (`append`, fatiamento) e mapas (idioma `valor, ok`).
- **Funções:** múltiplos retornos, variádicas, recursão, `defer`, `panic` e `recover`.
- **Ponteiros:** passagem por valor × por referência.
- **Tipos e structs:** tipos próprios, métodos, receptores por ponteiro e composição.
- **Interfaces:** contratos pequenos e polimorfismo.
- **Concorrência:** goroutines, canais, canais com buffer, `select`, `sync.WaitGroup` e o padrão de *workers*.
- **Biblioteca padrão:** `fmt`, `strings`, `strconv`, `math`, `math/big`, `math/rand/v2`, `slices`, `time`, `log` e `sync`.

---

## 👤 Autor e contato

**Joemerson Maia**

- GitHub: [@JoemersonMaia](https://github.com/JoemersonMaia)
- LinkedIn: [Joemerson Maia](https://www.linkedin.com/in/joemerson-maia-198b39365/)

---

## 🙏 Créditos

Curso de Go do **Téo Me Why**. Este repositório contém o código que escrevi durante as aulas e nos exercícios.
