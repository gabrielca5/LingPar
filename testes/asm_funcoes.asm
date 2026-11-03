section .data
  format_out: db "%d", 10, 0 ; format do printf
  format_in: db "%d", 0 ; format do scanf
  scan_int: dd 0 ; 32-bits integer
  global_g: dd 0 ; var g

section .text
  extern printf
  extern scanf
  extern fflush
  extern stdout
  global main ; início do programa

main:
  push ebp ; guarda o EBP
  mov ebp, esp ; zera a pilha

  ; aqui começa o codigo gerado (globais, funções e a chamada da main):
mov eax, 10
mov [global_g], eax ; initialize var g
jmp end_func_sub3 ; pula o corpo da função
func_sub3:
push ebp ; guarda o EBP de quem chamou
mov ebp, esp ; zera a pilha da função
mov eax, [ebp+16]
push eax
mov eax, [ebp+12]
push eax
mov eax, [ebp+8]
pop ecx
sub eax, ecx
pop ecx
sub eax, ecx
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
end_func_sub3:
jmp end_func_mostra ; pula o corpo da função
func_mostra:
push ebp ; guarda o EBP de quem chamou
mov ebp, esp ; zera a pilha da função
mov eax, [ebp+8]
push eax
push format_out
call printf
add esp, 8
mov eax, [ebp+8]
push eax
mov eax, [global_g]
pop ecx
add eax, ecx
mov [global_g], eax
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
end_func_mostra:
jmp end_func_ehPar ; pula o corpo da função
func_ehPar:
push ebp ; guarda o EBP de quem chamou
mov ebp, esp ; zera a pilha da função
mov eax, 0
push eax
mov eax, [ebp+8]
pop ecx
cmp eax, ecx
mov eax, 0
mov ecx, 1
cmove eax, ecx
cmp eax, 0
je endif_38
mov eax, 1
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
endif_38:
mov eax, 1
push eax
mov eax, [ebp+8]
pop ecx
sub eax, ecx
push eax ; argumento 1
call func_impar
add esp, 4 ; desempilha os argumentos
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
end_func_ehPar:
jmp end_func_impar ; pula o corpo da função
func_impar:
push ebp ; guarda o EBP de quem chamou
mov ebp, esp ; zera a pilha da função
mov eax, 0
push eax
mov eax, [ebp+8]
pop ecx
cmp eax, ecx
mov eax, 0
mov ecx, 1
cmove eax, ecx
cmp eax, 0
je endif_51
mov eax, 0
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
endif_51:
mov eax, 1
push eax
mov eax, [ebp+8]
pop ecx
sub eax, ecx
push eax ; argumento 1
call func_ehPar
add esp, 4 ; desempilha os argumentos
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
end_func_impar:
jmp end_func_fib ; pula o corpo da função
func_fib:
push ebp ; guarda o EBP de quem chamou
mov ebp, esp ; zera a pilha da função
mov eax, 2
push eax
mov eax, [ebp+8]
pop ecx
cmp eax, ecx
mov eax, 0
mov ecx, 1
cmovl eax, ecx
cmp eax, 0
je endif_64
mov eax, [ebp+8]
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
endif_64:
mov eax, 2
push eax
mov eax, [ebp+8]
pop ecx
sub eax, ecx
push eax ; argumento 1
call func_fib
add esp, 4 ; desempilha os argumentos
push eax
mov eax, 1
push eax
mov eax, [ebp+8]
pop ecx
sub eax, ecx
push eax ; argumento 1
call func_fib
add esp, 4 ; desempilha os argumentos
pop ecx
add eax, ecx
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
end_func_fib:
jmp end_func_fat ; pula o corpo da função
func_fat:
push ebp ; guarda o EBP de quem chamou
mov ebp, esp ; zera a pilha da função
mov eax, 2
push eax
mov eax, [ebp+8]
pop ecx
cmp eax, ecx
mov eax, 0
mov ecx, 1
cmovl eax, ecx
cmp eax, 0
je endif_81
mov eax, 1
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
endif_81:
mov eax, 1
push eax
mov eax, [ebp+8]
pop ecx
sub eax, ecx
push eax ; argumento 1
call func_fat
add esp, 4 ; desempilha os argumentos
push eax
mov eax, [ebp+8]
pop ecx
imul ecx
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
end_func_fat:
jmp end_func_main ; pula o corpo da função
func_main:
push ebp ; guarda o EBP de quem chamou
mov ebp, esp ; zera a pilha da função
sub esp, 4 ; var x [ebp-4]
mov eax, 7
mov [ebp-4], eax ; initialize var x
mov eax, 3
push eax ; argumento 3
mov eax, 20
push eax ; argumento 2
mov eax, 100
push eax ; argumento 1
call func_sub3
add esp, 12 ; desempilha os argumentos
push eax
push format_out
call printf
add esp, 8
mov eax, 5
push eax ; argumento 1
call func_mostra
add esp, 4 ; desempilha os argumentos
mov eax, [global_g]
push eax
push format_out
call printf
add esp, 8
mov eax, 10
push eax ; argumento 1
call func_ehPar
add esp, 4 ; desempilha os argumentos
push eax
push format_out
call printf
add esp, 8
mov eax, 7
push eax ; argumento 1
call func_ehPar
add esp, 4 ; desempilha os argumentos
push eax
push format_out
call printf
add esp, 8
mov eax, 15
push eax ; argumento 1
call func_fib
add esp, 4 ; desempilha os argumentos
push eax
push format_out
call printf
add esp, 8
mov eax, 12
push eax ; argumento 1
call func_fat
add esp, 4 ; desempilha os argumentos
push eax
push format_out
call printf
add esp, 8
mov eax, 1
push eax ; argumento 3
mov eax, 0
push eax ; argumento 2
mov eax, 0
push eax ; argumento 1
call func_sub3
add esp, 12 ; desempilha os argumentos
push eax
push scan_int
push format_in
call scanf
add esp, 8
mov eax, dword [scan_int]
pop ecx
sub eax, ecx
push eax
push format_out
call printf
add esp, 8
sub esp, 4 ; var x [ebp-8]
mov eax, 1
mov [ebp-8], eax ; initialize var x
sub esp, 4 ; var y [ebp-12]
mov eax, 2
mov [ebp-12], eax ; initialize var y
mov eax, 2
push eax ; argumento 3
mov eax, 4
push eax ; argumento 2
mov eax, 9
push eax ; argumento 1
call func_sub3
add esp, 12 ; desempilha os argumentos
push eax ; argumento 3
mov eax, [ebp-12]
push eax ; argumento 2
mov eax, [ebp-8]
push eax ; argumento 1
call func_sub3
add esp, 12 ; desempilha os argumentos
push eax
push format_out
call printf
add esp, 8
mov eax, [ebp-4]
push eax
push format_out
call printf
add esp, 8
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
end_func_main:
call func_main

  ; aqui termina o código gerado

  push dword [stdout] ; força o printf a escrever
  call fflush
  add esp, 4

  mov esp, ebp ; reestabelece a pilha
  pop ebp

  ; chamada de saida
  mov eax, 1
  xor ebx, ebx
  int 0x80
