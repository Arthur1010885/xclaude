---
name: artifacts
description: Cria artefatos visuais autocontidos — página HTML, dashboard, pôster, infográfico ou app de uma tela — bonitos, responsivos e prontos para abrir sem servidor.
---

# Construir artefatos visuais

## Antes de desenhar
1. **Defina o público e o uso**: é para apresentar, imprimir, ou operar todo dia? Isso decide
   densidade, tipografia e contraste.
2. **Escolha a paleta** com um critério: uma cor dominante, uma de apoio, uma de destaque, e neutros.
   Nada de seis cores saturadas competindo. Contraste de texto ≥ 4.5:1.
3. **Escolha a tipografia**: uma família para títulos, uma para texto (ou a mesma em pesos
   diferentes). Tamanho base 16px, linha 1.5, escala de 1.25 entre níveis.
4. **Esboce a hierarquia em texto** antes do CSS: o que o olho vê primeiro, segundo, terceiro.

## Regras de layout
- Grid de 8px para espaçamento; alinhamento consistente à esquerda; margem generosa.
- Uma ideia por seção; se tem duas mensagens, são duas seções.
- Dado primeiro, decoração depois: gráfico só se ele responde a uma pergunta.
- Responsivo por padrão: `clamp()` para tipografia, grid com `auto-fit`, nada de largura fixa em px
  que quebra no celular.
- Estados vazios e de erro desenhados, não esquecidos.

## Entrega técnica
- Um arquivo `.html` com CSS embutido em `<style>`; JS só se houver interação real.
- Sem CDN quando o artefato precisa funcionar offline: fonte do sistema (`system-ui`, `Georgia`,
  `ui-monospace`) ou `@font-face` embutido.
- Sem framework para uma tela; React só se o artefato for um app com estado.
- Comente as seções do CSS. Nome de classe descreve função (`.kpi-card`), não aparência (`.orange-box`).
- Acessibilidade: `lang`, `alt`, `label`, foco visível, contraste, `prefers-reduced-motion`.

## Gráficos
- Eixo começa em zero quando a leitura é de magnitude; se cortar, diga isso na legenda.
- Rótulo direto no elemento em vez de legenda distante.
- Cor com significado consistente entre gráficos; nunca só cor para distinguir série (use forma/rótulo).
- Se for número, mostre o número; gráfico para uma única métrica é enfeite.

## Verificação
Abra o arquivo, confira em 375px e 1280px, e teste com o conteúdo real (não "Lorem ipsum"). Texto
longo que estoura, tabela que vaza e gráfico sem dado são os defeitos mais comuns.

## Formato da resposta
Entregue o arquivo pronto, diga onde salvar, o que ele mostra e como abrir. Se usou imagem externa,
garanta que está local e com licença clara.
