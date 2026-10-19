section .data
  format_out: db "%d", 10, 0 ; format do printf
  format_in: db "%d", 0 ; format do scanf
  scan_int: dd 0 ; 32-bits integer

section .text
  extern printf
  extern scanf
  extern fflush
  extern stdout
  global main ; início do programa

main:
  push ebp ; guarda o EBP
  mov ebp, esp ; zera a pilha

  ; aqui começa o codigo gerado:
sub esp, 4 ; var a [ebp-4]
mov eax, 10
mov [ebp-4], eax ; initialize var a
sub esp, 4 ; var b [ebp-8]
mov eax, 3
mov [ebp-8], eax ; initialize var b
sub esp, 4 ; const c [ebp-12]
mov eax, 7
mov [ebp-12], eax
mov eax, [ebp-8]
push eax
mov eax, [ebp-4]
pop ecx
cdq
idiv ecx
push eax
push format_out
call printf
add esp, 8
mov eax, [ebp-8]
push eax
mov eax, [ebp-4]
pop ecx
xor eax, ecx
push eax
push format_out
call printf
add esp, 8
mov eax, [ebp-12]
push eax
mov eax, [ebp-4]
neg eax
pop ecx
add eax, ecx
push eax
push format_out
call printf
add esp, 8
mov eax, 0
push eax
mov eax, [ebp-8]
push eax
mov eax, [ebp-4]
pop ecx
cmp eax, ecx
mov eax, 0
mov ecx, 1
cmove eax, ecx
xor eax, 1
push eax
mov eax, [ebp-8]
push eax
mov eax, [ebp-4]
pop ecx
cmp eax, ecx
mov eax, 0
mov ecx, 1
cmovg eax, ecx
pop ecx
and eax, ecx
pop ecx
or eax, ecx
cmp eax, 0
je endif_37
mov eax, 1
push eax
push format_out
call printf
add esp, 8
endif_37:
sub esp, 4 ; var i [ebp-16]
sub esp, 4 ; var j [ebp-20]
mov eax, 0
mov [ebp-16], eax
loop_73:
mov eax, 2
push eax
mov eax, [ebp-16]
pop ecx
cmp eax, ecx
mov eax, 0
mov ecx, 1
cmovl eax, ecx
cmp eax, 0
je exit_73
mov eax, 0
mov [ebp-20], eax
loop_72:
mov eax, 2
push eax
mov eax, [ebp-20]
pop ecx
cmp eax, ecx
mov eax, 0
mov ecx, 1
cmovl eax, ecx
cmp eax, 0
je exit_72
mov eax, [ebp-20]
push eax
mov eax, 10
push eax
mov eax, [ebp-16]
pop ecx
imul ecx
pop ecx
add eax, ecx
push eax
push format_out
call printf
add esp, 8
mov eax, 1
push eax
mov eax, [ebp-20]
pop ecx
add eax, ecx
mov [ebp-20], eax
jmp loop_72
exit_72:
mov eax, 1
push eax
mov eax, [ebp-16]
pop ecx
add eax, ecx
mov [ebp-16], eax
jmp loop_73
exit_73:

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
