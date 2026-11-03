section .data
  format_out: db "%d", 10, 0 ; format do printf
  format_in: db "%d", 0 ; format do scanf
  scan_int: dd 0 ; 32-bits integer
  global_b: dd 0 ; var b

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
mov eax, 5
mov [global_b], eax ; initialize var b
jmp end_func_soma ; pula o corpo da função
func_soma:
push ebp ; guarda o EBP de quem chamou
mov ebp, esp ; zera a pilha da função
sub esp, 4 ; var a [ebp-4]
mov eax, [ebp+12]
push eax
mov eax, [ebp+8]
pop ecx
add eax, ecx
mov [ebp-4], eax
mov eax, [ebp-4]
push eax
push format_out
call printf
add esp, 8
mov eax, [ebp-4]
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
mov esp, ebp ; reestabelece a pilha de quem chamou
pop ebp
ret
end_func_soma:
jmp end_func_main ; pula o corpo da função
func_main:
push ebp ; guarda o EBP de quem chamou
mov ebp, esp ; zera a pilha da função
sub esp, 4 ; var a [ebp-4]
sub esp, 4 ; var b [ebp-8]
mov eax, 3
mov [ebp-4], eax
mov eax, 4
push eax ; argumento 2
mov eax, [ebp-4]
push eax ; argumento 1
call func_soma
add esp, 8 ; desempilha os argumentos
mov [ebp-8], eax
mov eax, [ebp-8]
push eax
push format_out
call printf
add esp, 8
mov eax, [ebp-4]
push eax
push format_out
call printf
add esp, 8
mov eax, [global_b]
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
