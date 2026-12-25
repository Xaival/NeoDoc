# NeoDoc

**Editor de documentos por bloques · Beta 2026.12.25**

Crea guías, apuntes o manuales con índice, tablas, fórmulas, imágenes, vídeos y apartados desplegables. El documento y el editor van juntos: quien lo reciba puede leerlo y editarlo sin instalar nada.

**[Probar NeoDoc en el navegador](https://xaival.github.io/NeoDoc/html/NeoDoc.html)** · **[Descargar todo en ZIP](https://github.com/Xaival/NeoDoc/archive/refs/heads/main.zip)**

- [Qué archivo necesito](#qué-archivo-necesito)
- [Primeros pasos](#primeros-pasos)
- [Qué puedes añadir](#qué-puedes-añadir)
- [Atajos útiles](#atajos-útiles)
- [Imágenes, audio y vídeo](#imágenes-audio-y-vídeo)
- [Exportar e importar](#exportar-e-importar)
- [Recuperar cambios](#recuperar-cambios)
- [Programa para Windows y Linux](#programa-para-windows-y-linux)
- [Instalar en un servidor](#instalar-en-un-servidor)
- [Para quien modifica el código](#para-quien-modifica-el-código)

## Qué archivo necesito

| Quiero… | Uso |
| --- | --- |
| Escribir en mi equipo y compartir un archivo que se abre en cualquier navegador | [NeoDoc.html](./html/NeoDoc.html) |
| Llevar el documento con sus imágenes y vídeos en un solo programa | [NeoDoc.exe](./go/NeoDoc.exe) en Windows o [NeoDoc-linux](./go/NeoDoc-linux) en Linux |
| Publicarlo en una web con PHP y editarlo con contraseña | [NeoDoc.php](./php/NeoDoc.php) |
| Publicarlo en mi propio servidor, sin PHP | [go-server](./go-server/) |

Si dudas, empieza con `NeoDoc.html`. El editor es el mismo en todas y puedes pasar un documento de una a otra.

Los archivos terminados en `-min` hacen lo mismo y ocupan menos.

## Primeros pasos

1. [Descarga el ZIP](https://github.com/Xaival/NeoDoc/archive/refs/heads/main.zip), extráelo y abre `html/NeoDoc.html`.
2. Pulsa **Editar** en el menú lateral. Verás un documento de ejemplo con todos los bloques.
3. En un texto vacío, escribe `/` y elige qué añadir.
4. Pulsa **Vista** para ver cómo queda.
5. Pulsa **Guardar** y elige dónde. Para seguir otro día, abre el archivo que guardaste.

## Qué puedes añadir

| Bloque | Para qué sirve |
| --- | --- |
| **Título** y **Texto** | Escribir. El índice lateral se crea solo con los títulos. |
| **Lista** | Puntos o números que pueden contener imágenes, tablas u otras listas. |
| **Desplegable**, **Agrupación** y **Pestañas** | Ordenar u ocultar contenido. |
| **Columnas** | Poner contenido en una, dos o tres columnas. |
| **Tabla** | Datos en celdas, con distintos bordes y colores. |
| **Ecuación** | Fórmulas. Con **fx** las pones dentro de un párrafo. |
| **Imagen** y **Multimedia** | Imágenes con zoom, audio y vídeo. |
| **Iframe** | Mostrar otra página web, si esa página lo permite. |
| **Código** | Fragmentos de código con colores y botón de copiar. |
| **Personalizado** | Bloques propios con HTML y CSS, y conversaciones. |

En **Configuración** cambias el icono, los colores, la letra y el índice.

- **Índice desplegable:** pliega los títulos. El número de **Desplegar** decide cómo aparece al abrir: 0, todo abierto; 1, todo plegado; 2, con el primer nivel abierto, y así hasta 5.
- **Espaciado entre párrafos** y **Sangría de títulos:** se guardan en tu navegador, no en el documento. Otra persona no los verá igual.

### Conversaciones

En **Personalizado** hay plantillas de chat con el aspecto de WhatsApp, Instagram, Twitter y Hangouts. Son solo un diseño: no se conectan a ninguna cuenta.

- **Añadir un mensaje:** usa el formulario que hay junto al chat o debajo.
- **Editar o eliminar:** pasa el ratón por el mensaje y pulsa la flecha de su esquina.
- **Citar:** elige **Copiar ID** en ese menú y pégalo en **ID del mensaje citado**.
- **Exportar o importar el chat:** usa el menú de su esquina superior.

## Atajos útiles

El **tirador** es el control que aparece junto a cada bloque al editar.

| Haz esto | Y pasa esto |
| --- | --- |
| Arrastra el tirador | Mueves el bloque. La línea azul indica dónde quedará. |
| Arrástralo al lateral de otro bloque | Se crean dos columnas, si la ventana es ancha. |
| Haz clic en la barra de una sección con columnas | Cambias el número de columnas y su ancho. |
| Arrastra desde un espacio vacío | Seleccionas varios bloques. |
| `G` con varios bloques seleccionados | Los agrupas. |
| `Tab` | Metes el bloque en el contenedor de encima. |
| `Mayús+Tab` | Lo sacas, junto con los que tiene debajo. |
| Intro dos veces seguidas en un texto | Lo divides por el cursor en dos bloques. |
| Retroceso al principio de un texto | Lo unes con el de arriba. |
| Suprimir al final de un texto | Lo unes con el de abajo. |
| Intro dos veces en la última fila de una tabla | Añades una fila. |
| Clic derecho sobre celdas seleccionadas | Añades o eliminas filas y columnas. |
| `Ctrl+Z` y `Ctrl+Y` | Deshaces y rehaces. |

### Pasar bloques a otro documento

Abre los dos documentos en **Editar**, con las ventanas una al lado de la otra.

- **Copiar:** arrastra el tirador a la otra ventana.
- **Mover:** igual, pero mantén `Mayús` al soltar.
- **Con el teclado:** `Ctrl+C` o `Ctrl+X` en un documento y `Ctrl+V` en el otro.
- **Entre navegadores o ediciones distintas:** mantén `Alt` al empezar a arrastrar.

Al terminar, guarda los documentos que hayas cambiado.

Con `Alt` o con el teclado, las rutas de las imágenes no cambian. Si los documentos están en carpetas distintas, puede que no se vean.

## Imágenes, audio y vídeo

Hay dos formas de añadirlos:

- **Dentro del documento (Base64):** viajan siempre con él, pero lo hacen más pesado.
- **En una carpeta al lado:** el documento pesa menos, pero tienes que enviar también la carpeta. Por ejemplo, escribe `./multimedia/foto.jpg` en **Ruta relativa del archivo**.

Poco después de abrir el documento, NeoDoc revisa sus archivos y te avisa una vez si falta alguno. En una web publicada lo hace al pulsar **Editar**. La campana muestra la lista. Comprueba que el nombre coincida, también en las mayúsculas.

**Ondas de los audios de los chats:** se dibujan solas. Si abres el HTML desde el disco, al reproducir uno aparece **Cargar ondas**: púlsalo, elige la carpeta de los audios y guarda el documento para conservarlas.

## Exportar e importar

En modo **Editar**, deja el ratón un segundo sobre el icono de guardar, en la barra lateral, o púlsalo con el botón derecho. También está en **Configuración > Importar y exportar**, con la explicación de cada opción.

| Botón | Qué hace |
| --- | --- |
| **Exportar JSON** | Descarga el documento con sus ajustes. De los archivos que están en carpetas guarda solo la ruta. |
| **Importar** | Abre un JSON, o un `.neodoc` de versiones anteriores, y **reemplaza** el documento actual. |

Para **añadir** otro documento sin borrar el tuyo, arrastra su JSON sobre el editor.

> [!IMPORTANT]
> Importa solo archivos de confianza: pueden incluir código que se ejecuta al guardar y volver a abrir el documento.

### Llevar también las imágenes, los audios y los vídeos

Los archivos incrustados van dentro del JSON. Los que están en una carpeta, no. Puedes conservarlos de dos formas:

- **Copia la carpeta:** guarda el documento nuevo junto a la misma carpeta `multimedia` y se verán.
- **Elígelos al importar:** en la ventana de **Importar**, selecciona a la vez el JSON y sus archivos.

En los programas para Windows y Linux, los archivos están dentro del propio programa. Para sacarlos, ábrelo con [7-Zip](https://www.7-zip.org/) y copia su carpeta `multimedia`.

Las conversaciones de los chats se exportan aparte, como `.neodoc` y con sus archivos. Si abres el HTML desde el disco, el navegador necesita tu permiso para incluirlos: pulsa **Exportar con todo** en el aviso y elige la carpeta del documento.

### Actualizar un documento a un NeoDoc nuevo

Cada documento lleva dentro su propio editor, así que descargar una versión nueva no cambia los que ya tenías. Para actualizar uno:

1. Ábrelo y expórtalo. En versiones antiguas, el botón **Exportar** está en el menú lateral.
2. Abre el NeoDoc nuevo e impórtalo.
3. Guárdalo con otro nombre en la misma carpeta, para que encuentre sus imágenes, y conserva el original hasta comprobar que todo está bien.

El historial no se traslada. La versión de cada documento está en **Configuración > Ayuda**.

## Recuperar cambios

**Historial**, en el menú lateral, permite volver a un estado anterior.

| Edición | Dónde se guarda el historial |
| --- | --- |
| HTML | En el navegador. Se borra tras 24 horas sin usarlo. |
| PHP y servidor Go | En el servidor. |
| Programas para Windows y Linux | Dentro del propio programa. **Quien reciba el archivo podrá verlo.** |

- **Si cerraste sin guardar:** abre el documento, pulsa **Editar** y mira en **Historial**. Si quedó una copia recuperable, un aviso te la ofrecerá al abrir.
- **Si editaste en dos pestañas a la vez** y sale un aviso de conflicto, exporta el borrador antes de recargar.

**Notificaciones:** los mensajes breves se cierran a los 8 segundos y los demás, a los 30. Con el ratón encima no se cierran. La campana del menú lateral guarda los de esta sesión hasta que cierres o recargues la página.

## Programa para Windows y Linux

### Windows

1. Copia [NeoDoc.exe](./go/NeoDoc.exe) y ponle el nombre de tu documento, por ejemplo `Apuntes.exe`.
2. Ábrelo, edita y pulsa **Guardar**. Todo queda dentro de ese archivo.
3. Compártelo si quieres. Quien lo reciba podrá leerlo y editarlo.

Cada copia es un documento. Conserva `NeoDoc.exe` sin usar para crear los siguientes.

- **Si Windows muestra un aviso al abrirlo:** es porque el programa no está firmado. Pulsa **Más información > Ejecutar de todas formas**.
- **Si el correo lo bloquea:** compártelo con un enlace de Drive, OneDrive o similar.
- **Requisitos:** Windows de 64 bits y una carpeta donde se pueda escribir, como Documentos.
- **Para enviarlo sin el historial:** exporta el documento e impórtalo en una copia nueva del programa, [con sus archivos](#llevar-también-las-imágenes-los-audios-y-los-vídeos).

### Linux

Funciona igual, en Linux de 64 bits (x86-64). Desde una terminal:

```bash
cp NeoDoc-linux Apuntes
chmod +x Apuntes
./Apuntes
```

Un `.exe` no se abre en Linux ni al revés. Para pasar un documento de uno a otro, exporta e importa [con sus archivos](#llevar-también-las-imágenes-los-audios-y-los-vídeos).

> [!NOTE]
> La versión para Linux todavía no se ha probado en un equipo real.

## Instalar en un servidor

> [!WARNING]
> Al principio se entra con usuario `admin` y contraseña `admin`. **Cámbialos antes de publicarlo.** Cualquiera que los conozca podrá editar el documento.

La contraseña protege la edición, no la lectura. Si el documento es privado, limita también el acceso desde tu servidor web. Usa siempre HTTPS.

### Con PHP

Necesitas PHP 8.1 o posterior con la extensión DOM y permiso de escritura en la carpeta. No usa base de datos.

Para probarlo en tu equipo, abre una terminal en la carpeta `php` y ejecuta:

```bash
php -S 127.0.0.1:8000 -t .
```

Después abre <http://127.0.0.1:8000/NeoDoc.php> y pulsa **Editar**.

<details>
<summary><strong>Cambiar el usuario y la contraseña</strong></summary>

Define estas dos variables de entorno en tu servidor:

- `NEODOC_USERNAME`: el usuario.
- `NEODOC_PASSWORD_HASH`: el hash de la contraseña, no la contraseña tal cual.

Si defines solo el usuario, la contraseña seguirá siendo `admin`.

Para probarlo en tu equipo con PowerShell 7:

```powershell
$env:NEODOC_USERNAME = Read-Host 'Usuario'
$env:NEODOC_PASSWORD_HASH = Read-Host 'Contraseña' -MaskInput |
    php -r 'echo password_hash(rtrim(fgets(STDIN), chr(13).chr(10)), PASSWORD_DEFAULT);'
php -S 127.0.0.1:8000 -t .
```

Esto solo vale para esa ventana. En el servidor, defínelas de forma permanente y comprueba que `admin` ya no funciona.

</details>

### Con el servidor Go

Con Docker instalado, desde la carpeta `go-server/servidor`:

```bash
chown -R 1001:1001 ../pagina claves
docker compose up -d --build
docker exec -it neodoc /app clave USUARIO
```

La última orden crea tu usuario y te pide la contraseña. Abre `http://IP-DEL-SERVIDOR:8080`. Para usarlo con un proxy o actualizarlo, mira su [guía](./go-server/README.md).

### Archivos y límites

Los archivos que subes se guardan en `multimedia/`. Los que dejas de usar **se borran solos** a los 30 días. En los programas para Windows y Linux se quitan al abrir el documento, sin esperar.

NeoDoc no mira los documentos de otras carpetas: si alguno usa imágenes de este `multimedia/`, cópialas a la suya.

<details>
<summary><strong>Tamaños máximos</strong></summary>

| | PHP y servidor Go | Windows y Linux |
| --- | ---: | ---: |
| Documento | 64 MiB | 64 MiB |
| Historial | 8 MiB | 8 MiB |
| Cada archivo que subes | 20 MiB | 500 MiB |
| Cada archivo de otra web al exportar un chat | 20 MiB | 200 MiB |
| Documento que importas, sin sus archivos | 128 MiB | 128 MiB |

En `NeoDoc.html`, los archivos que importes pueden sumar hasta 90 MiB.

En PHP, tu alojamiento puede tener límites más bajos: revisa `upload_max_filesize` y `post_max_size`. Para incluir imágenes de otras webs al exportar un chat, activa `allow_url_fopen` y la extensión OpenSSL.

</details>

## Para quien modifica el código

```
NeoDoc/
├── html/                  # NeoDoc.html y su versión ligera
├── php/                   # NeoDoc.php y su versión ligera
├── go/
│   ├── NeoDoc.exe         # Programa para Windows
│   ├── NeoDoc-linux       # Programa para Linux
│   ├── NeoDoc.go          # El código de los dos
│   └── compilar.bat       # Crea los dos programas
├── go-server/
│   ├── servidor/          # El programa del servidor
│   └── pagina/            # El documento y sus archivos
├── AGENTS.md              # Instrucciones para asistentes de IA
├── LICENCIA.txt           # Licencias
└── Pendientes NeoDoc.md   # Mejoras sin hacer
```

Todas las ediciones llevan el mismo editor, pero **no se actualizan solas**. Los cambios se pasan a mano en este orden:

1. `NeoDoc.html` y `NeoDoc.php`.
2. Sus versiones `-min`.
3. El documento de `NeoDoc.php` se copia a `go-server/pagina/documento.html` y a `NeoDoc.go`.
4. `compilar.bat` crea `NeoDoc.exe` y `NeoDoc-linux`.

<details>
<summary><strong>Crear los programas</strong></summary>

Instala [Go](https://go.dev/dl/). La primera vez necesitas internet.

**En Windows,** haz doble clic en `go/compilar.bat`. Pregunta antes de sustituir un programa que ya exista. Los nuevos salen en blanco: si has escrito en los anteriores, exporta antes el documento.

**En Linux,** copia `NeoDoc.go` a una carpeta vacía y ejecuta allí:

```bash
go mod init neodoc
go get golang.org/x/net/html@v0.65.0
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o NeoDoc-linux .
```

</details>

### Trabajar con una IA

Para que un asistente de IA pase apuntes, audios o conversaciones a un documento, dale el documento, el material y el archivo [AGENTS.md](./AGENTS.md). Revisa el resultado en una copia.

## Licencia

Está en [LICENCIA.txt](./LICENCIA.txt), junto con las de los componentes que usa NeoDoc. Si compartes NeoDoc, incluye ese archivo.
