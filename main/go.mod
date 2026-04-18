module main

go 1.25.0

replace student => C:\Users\Влад\Desktop\работа\моя\ОАиП\VScode\lab4\student

replace builder => C:\Users\Влад\Desktop\работа\моя\ОАиП\VScode\lab4\builder

replace worker => C:\Users\Влад\Desktop\работа\моя\ОАиП\VScode\lab4\worker

require student v0.0.0-00010101000000-000000000000

require (
	builder v0.0.0-00010101000000-000000000000 // indirect
	worker v0.0.0 // indirect
)
