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
sub esp, 4 ; var b [ebp-4]
mov eax, 5
mov [ebp-4], eax ; initialize var b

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
