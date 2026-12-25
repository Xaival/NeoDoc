# NeoDoc

**Editor de documentos interactivos por bloques · Beta 2026.12.25**

Crea una guía, unos apuntes o un manual con índice navegable, tablas, fórmulas, imágenes y contenido desplegable. Con la edición HTML, el documento y el editor viajan juntos en un archivo. En Windows y Linux también puedes llevarlo todo en un programa, con las imágenes y los vídeos dentro. Con las ediciones para servidor, en PHP o en Go, publicas el documento y lo editas desde el navegador.

[Probar NeoDoc en el navegador](https://xaival.github.io/NeoDoc/html/NeoDoc.html) · [Descargar el proyecto en ZIP](https://github.com/Xaival/NeoDoc/archive/refs/heads/main.zip) · [Ver el repositorio](https://github.com/Xaival/NeoDoc)

[Primeros pasos](#empieza-con-html) · [Mover secciones](#copiar-y-mover-secciones-entre-documentos) · [Conversaciones](#plantillas-de-chat) · [Transcripción con IA](#transcribir-con-ayuda-de-una-ia) · [Programa para Windows](#usar-el-programa-para-windows) · [Programa para Linux](#en-linux) · [Instalación PHP](#ejecutar-la-edición-php) · [Servidor Go](#ejecutar-el-servidor-go)

## Elige una edición

| Si quieres… | Edición | Archivo |
| --- | --- | --- |
| Trabajar en tu equipo y compartir un archivo que se abre en cualquier navegador | HTML | [NeoDoc.html](./html/NeoDoc.html) o [NeoDoc-min.html](./html/NeoDoc-min.html) |
| Llevar el documento, sus archivos y el editor en un solo programa | Programa | [NeoDoc.exe](./go/NeoDoc.exe) para Windows o [NeoDoc-linux](./go/NeoDoc-linux) para Linux |
| Editar con credenciales en un servidor con PHP | PHP | [NeoDoc.php](./php/NeoDoc.php) o [NeoDoc-min.php](./php/NeoDoc-min.php) |
| Lo mismo en un servidor propio, sin Apache ni PHP | Servidor Go | [go-server](./go-server/) |

Todas usan el mismo editor, y lo que exportas en una se abre en las demás. Las variantes minificadas ocupan menos espacio y ofrecen las mismas funciones que su edición normal. Si vas a modificar el código fuente, te resultará más fácil trabajar con los archivos normales.

## Empieza con HTML

1. [Descarga el ZIP](https://github.com/Xaival/NeoDoc/archive/refs/heads/main.zip), extráelo y abre `html/NeoDoc.html` en tu navegador. También puedes empezar con la [demo](https://xaival.github.io/NeoDoc/html/NeoDoc.html).
2. Pulsa **Editar** en el menú lateral. El documento de ejemplo muestra cada tipo de bloque y sus variantes: listas con secciones, títulos con color propio en el índice, tablas con distintos diseños o conversaciones con citas.
3. En un bloque de texto vacío, escribe `/` para abrir el menú de creación. Filtra escribiendo el nombre o prueba `/h2` para crear un subtítulo.
4. Pulsa **Vista** para comprobar cómo se verá el documento y **Guardar** para elegir el archivo de destino. Si el navegador no ofrece un selector, descargará una copia.
5. Para continuar otro día, abre el HTML que guardaste.

**Para compartir un solo archivo sin conexión**, incrusta las imágenes y los medios en Base64 o usa el [programa para Windows](#usar-el-programa-para-windows). Si usas rutas relativas, envía también los archivos y conserva la estructura de carpetas. Los recursos enlazados a sitios externos necesitan acceso a esos sitios.

### Imágenes, audio y vídeo

Si el documento está en `Curso/Guía.html` y la foto está en `Curso/multimedia/portada.jpg`, escribe `./multimedia/portada.jpg` en **Indicar ruta**. Puedes mover la carpeta `Curso` completa y conservar el enlace.

Si una imagen, un audio o un vídeo local no se puede cargar, aparece un aviso abajo a la derecha con la ruta afectada. Los fallos simultáneos se agrupan. En el lugar de la imagen verás **Imagen no disponible** y su ruta. Comprueba el nombre del archivo, las mayúsculas y los permisos. Los recursos de carga diferida pueden mostrar el aviso al acercarte a ellos.

En documentos grandes, NeoDoc aplaza la carga de medios y el cálculo de las ondas de audio hasta que te acercas al contenido. Para reducir el tamaño del documento, puedes dejar los archivos más pesados en una carpeta junto a él.

## Organiza el contenido

| Bloques | Qué puedes hacer |
| --- | --- |
| Título y texto | Crear encabezados, listas, enlaces y fórmulas en línea. El índice lateral se genera a partir de los títulos y destaca el apartado actual. |
| Lista | Crear elementos desordenados o numerados que pueden contener otras secciones. |
| Desplegable, agrupación y pestañas | Anidar secciones, plegar detalles, enlazar una agrupación y distribuir el contenido en una, dos o tres columnas. |
| Tabla | Pegar rangos de celdas, ajustar filas y columnas y elegir bordes y colores independientes para los temas claro y oscuro. |
| Ecuación | Componer fracciones, raíces, índices y otras expresiones. El botón **fx** permite insertar una fórmula dentro de un párrafo. |
| Imagen y multimedia | Mostrar imágenes con zoom, reproducir audio o vídeo y añadir enlaces a imágenes. |
| Iframe | Incrustar una página que lo permita y ajustar su carga y la pantalla completa. |
| Código | Elegir el lenguaje, resaltar la sintaxis y copiar el fragmento. |
| Personalizado | Crear bloques con HTML y CSS, guardarlos como plantillas y reutilizar las plantillas de conversación. |

Desde **Configuración** puedes cambiar el icono del documento, el comportamiento del índice, la sangría de los títulos, la tipografía, el espacio entre párrafos y los colores de ambos temas. En **Importar y exportar** están las opciones para llevar el documento a otro sitio o abrir otro, con una explicación de cada una. En **Ayuda** encontrarás la versión instalada y el enlace al proyecto.

Con **Índice desplegable** puedes plegar los títulos secundarios. Al activarlo aparece **Desplegar**, un número que decide cómo se ve el índice cada vez que abres o recargas el documento: 0 lo muestra todo desplegado; 1, todo plegado; 2, con el primer nivel desplegado; y así hasta 5. Lo que abras o cierres a mano dura hasta la siguiente recarga. El número se guarda con el documento.

**Índice en una línea** viene activado y acorta los títulos largos con puntos suspensivos. Puedes desactivarlo en **Configuración > General**. La elección se guarda con el documento.

> [!NOTE]
> El **espaciado entre párrafos** y la **sangría de títulos** se guardan en el navegador, no en el documento, salvo en los programas para Windows y Linux. Otra persona, u otro navegador, verá los valores de serie: 10 px y sangría activada.

### Listas con secciones

La lista es un bloque propio, distinto del desplegable. Añádela con **Lista** y pulsa **Editar** para cambiar entre **Desordenada** y **Numerada**. En lectura se ve igual que una lista de un bloque de texto, pero cada elemento puede contener imágenes, tablas u otras listas.

- En **Numerada**, deja el número vacío para continuar la serie o escribe uno para empezar desde ahí. El siguiente elemento continúa a partir de él.
- Para anidar, coloca un elemento dentro de otro.

### Color de texto y resaltado

Selecciona un fragmento y mueve el selector de **color de texto** o **resaltado** para ver el resultado. NeoDoc aplica el color al pulsar fuera del selector o Intro. Puedes probar varios tonos sin crear una revisión por cada movimiento.

### Atajos y gestos

| Acción | Resultado |
| --- | --- |
| Escribir `/`, usar las flechas y pulsar Intro | Elegir un tipo de bloque sin salir del teclado. |
| Arrastrar el tirador de un bloque | Mover el bloque hasta la posición marcada en azul. Gira la rueda o acércate al borde superior o inferior para recorrer el documento sin soltarlo. `Esc` cancela. |
| Arrastrar un bloque hasta el lateral izquierdo o derecho de otro | Crear dos columnas. Una línea azul vertical indica el lado en el que quedará el bloque. Necesita una ventana ancha, porque en pantallas estrechas las columnas se muestran una bajo otra. |
| Hacer clic en la barra superior de una sección con columnas | Elegir entre una, dos o tres columnas y cuál es más ancha. Al reducir columnas, su contenido pasa a la anterior. |
| Arrastrar desde un espacio libre | Seleccionar varios bloques con el lazo. |
| Seleccionar varios bloques y pulsar `G` | Reunirlos en una agrupación, en el lugar del primero. |
| Seleccionar bloques y pulsar `Tab` | Meterlos en la agrupación, el desplegable, la lista o el título desplegable que tienen justo encima. |
| Seleccionar un bloque que está dentro de otro y pulsar `Mayús+Tab` | Sacarlo junto con todos los que tiene debajo. Funciona en agrupaciones, pestañas, desplegables, listas y títulos desplegables. Si una agrupación se queda sin bloques, desaparece. |
| Elegir **Copiar formato**, seleccionar otro bloque del mismo tipo y pulsar `Ctrl+V` | Aplicar los ajustes de formato al destino. |
| Pulsar Intro dos veces rápidamente en un título o texto | Crear un bloque de texto debajo. En un texto, lo que esté después del cursor pasa al bloque nuevo. Dentro de una lista, Intro funciona como siempre. |
| Pulsar Retroceso al principio de un bloque de texto | Pasar su contenido, con el mismo formato, al final del bloque de texto que tiene justo encima. |
| Pulsar Suprimir al final de un bloque de texto | Traer a ese bloque, con el mismo formato, el contenido del bloque de texto que tiene justo debajo. |
| Pulsar Intro dos veces rápidamente en la última fila de una tabla | Añadir una fila y continuar en la misma columna. |
| Pulsar ↑ o ↓ en la primera o última línea de un bloque de texto | Pasar al bloque anterior o siguiente. |
| Usar las flechas dentro de una tabla | Pasar a la celda contigua al alcanzar el extremo del texto. |
| Pegar texto de una web, un documento u otro bloque | El texto toma el tamaño y la fuente del lugar donde lo pegas. Se conservan las negritas, las cursivas y los enlaces. |
| Pegar varias celdas en una tabla | Distribuir los valores y dejar seleccionado el rango pegado. Puedes copiarlo otra vez o pulsar `Esc` para quitar la selección. |
| Seleccionar celdas y pulsar `Supr` | Vaciar su contenido. Si seleccionas una fila o columna completa desde su control, `Supr` elimina esa fila o columna. |
| Hacer clic derecho sobre un rango | Añadir o eliminar varias filas o columnas según la selección. |
| Pulsar `Ctrl+Z` o `Ctrl+Y` | Deshacer o rehacer con el historial activo. |

## Copiar y mover secciones entre documentos

Abre los dos documentos en **Editar**. Para arrastrar con el ratón, coloca las ventanas una al lado de la otra. Puedes seleccionar varios bloques antes de empezar.

| Acción | Cómo hacerlo |
| --- | --- |
| Copiar con el ratón | Arrastra el tirador hasta la otra ventana y suéltalo en la línea azul. |
| Mover con el ratón | Haz lo mismo y mantén pulsada **Mayús** al soltar. El origen retira la selección cuando recibe la confirmación del destino. |
| Llevar bloques a otra edición o a otro navegador | Mantén pulsada **Alt** al empezar a arrastrar. Hace falta, por ejemplo, entre dos programas o entre un HTML y un servidor. |
| Copiar con el teclado | Selecciona los bloques por el tirador y pulsa `Ctrl+C`. Selecciona un bloque en el destino y pulsa `Ctrl+V` para insertarlos debajo. |
| Cortar con el teclado | Usa `Ctrl+X` y después `Ctrl+V`. Si falla el pegado, vuelve al origen y pulsa `Ctrl+Z` con el historial activo. |

Sin **Alt**, las dos ventanas deben ser del mismo navegador y estar abiertas de la misma forma: las dos desde el disco o las dos en el mismo servidor. Con **Alt**, si las ventanas no pueden comunicarse, el original se queda en su sitio aunque pulses **Mayús**.

Guarda el destino y, si has movido contenido, también el origen. Los medios incrustados viajan con los bloques. Si los documentos están en carpetas distintas, al arrastrar sin **Alt** NeoDoc copia los archivos al servidor o, en un HTML abierto desde el disco, ajusta la ruta para que siga llevando al original. Con **Alt** o con el teclado, las rutas no cambian.

## Guardar, importar y combinar documentos

**Guardar** conserva el documento en su edición actual. **Exportar .neodoc**, en **Configuración > Importar y exportar**, crea un archivo que puedes abrir en otra edición de NeoDoc, incluidas las variantes minificadas. Es un ZIP con esta estructura, estén donde estén los archivos del documento:

```
Mi documento.neodoc
├── documento.json
└── multimedia/
```

| Dónde está la imagen, el audio o el vídeo | Qué hace NeoDoc al exportar |
| --- | --- |
| En una carpeta junto al documento o en otra del equipo | Lo copia. Desde un servidor o con los programas, si está junto al documento. En un HTML abierto desde el disco, solo si has dado permiso para leer su carpeta. |
| Incrustado en Base64 | Lo saca a un archivo. |
| Enlazado a otra web | Lo descarga. Si esa web no lo permite, conserva el enlace y te avisa. |

| Para… | Usa… | Qué se conserva |
| --- | --- | --- |
| Trasladar un documento completo | **Exportar** en el origen y **Importar** en el destino | Se cargan el título, el icono, los bloques, las plantillas y la configuración del origen. Se reemplaza el documento abierto. |
| Añadir los bloques de otro documento sin borrar el actual | Arrastra un `.neodoc` sobre el editor en modo **Editar** | Se insertan sus bloques en la línea azul. El documento abierto mantiene su título, icono, configuración y plantillas. |
| Trasladar una conversación | Menú de la esquina superior del chat | Se intercambian los datos de esa conversación, por separado del resto del documento. |

Para combinar dos documentos, exporta el primero, abre el segundo y arrastra el `.neodoc` sobre el bloque junto al que quieras insertarlo. La mitad superior del bloque coloca el contenido antes y la inferior lo coloca después. Puedes deshacer la inserción con `Ctrl+Z`.

Al importar, las ediciones PHP y Go guardan los archivos en `./multimedia/` y la edición HTML los incrusta en el documento, con un máximo de 90 MiB. Los que superan el límite de subida del servidor o no son de un tipo admitido también se incrustan.

**Exportar .neodoc** descarga el archivo con un clic, sin preguntar nada. Si abres el HTML desde el disco, el navegador no deja leer los archivos enlazados por su ruta: el `.neodoc` conserva la ruta y un aviso te dice cuáles faltan. Para incluirlos, pulsa **Exportar con todo** en ese aviso, elige la carpeta del documento y pulsa **Permitir**. En Edge y Chrome, desde ese momento **Exportar .neodoc** los incluye solo, hasta que cierres el navegador. Después, **Exportar con todo** únicamente te pedirá que pulses **Permitir**. Mientras el permiso esté activo, también vale para otros HTML que abras desde el disco en ese navegador. Los navegadores sin esa función, como Brave o Firefox, la recuerdan solo hasta que recargues o cierres la página, y al elegirla pueden preguntar si quieres «subir» los archivos: es su texto habitual. Nada sale de tu equipo.

El navegador puede rechazar algunas carpetas, como las del sistema. Si te ocurre, vuelve a pulsar **Elegir carpeta** para usar otro selector.

El `.neodoc` no incluye el historial de revisiones, las páginas de los bloques Iframe ni los archivos a los que apunta un enlace. Si falta algún archivo, NeoDoc avisa al terminar.

En esa pestaña eliges entre dos formatos:

| Opción | Qué descarga | Cuándo usarla |
| --- | --- | --- |
| **Exportar .neodoc** | El documento con sus imágenes, audios y vídeos. | Para llevarlo a otra edición, a otra carpeta o a otra persona. |
| **Exportar JSON** | Un archivo de texto con el contenido y los ajustes. Lo incrustado en Base64 va dentro; de lo enlazado por su ruta solo se guarda la ruta. | Para una copia ligera que se abrirá en la misma carpeta, o para leer o procesar el contenido. |

**Importar** también admite JSON: los exportados desde ahí, los de versiones anteriores y el `documento.json` que hay dentro de un `.neodoc`. Para traer sus imágenes, audios y vídeos, selecciónalos junto con el JSON en la misma ventana. NeoDoc los reconoce por su nombre. Si no lo haces, las rutas se conservan como estén.

> [!IMPORTANT]
> Una importación completa puede incluir CSS y JavaScript personalizados. Revisa el origen del archivo antes de importarlo. El JavaScript personalizado se activa al guardar y volver a abrir el documento.

### Pasar un documento a una versión nueva

Cada archivo guardado, también los programas, lleva dentro la versión del editor con la que se creó. Descargar un NeoDoc nuevo no actualiza los documentos que ya tenías. Consulta la versión en **Configuración > Ayuda**.

1. Abre el documento antiguo y expórtalo como `.neodoc`. Si no tiene la pestaña **Importar y exportar**, usa el botón **Exportar** de la barra lateral.
2. Abre el NeoDoc nuevo y pulsa **Importar** en **Configuración > Importar y exportar**.
3. Revisa el resultado y guárdalo con otro nombre. Conserva el original hasta comprobarlo.

Las exportaciones hechas con versiones anteriores a la 2026.12.22 no incluyen **Numerar el índice** ni **Índice en una línea**. Revisa esos dos ajustes después de importar. El historial no se traslada. El reproductor de audio de los chats se actualiza solo, salvo que hayas modificado su código.

### Plantillas de chat

En **Personalizado** puedes crear conversaciones con la apariencia de WhatsApp, Instagram, Twitter o Google Hangouts. Son ejemplos editables dentro del documento. No se conectan a cuentas reales.

- Las cuatro plantillas tienen el mismo ancho y el mismo alto. En pantallas bajas se reducen por igual y los mensajes se recorren dentro del chat.
- Configura el contacto y añade texto, imágenes, audio o vídeo. Puedes subir varias imágenes de una vez.
- Al editar, cada chat muestra su formulario a la derecha, o debajo si no hay sitio. Elige texto, audio, imagen o vídeo, escribe y pulsa **Añadir**.
- Abre el menú de un mensaje para editarlo, copiar su ID o eliminarlo. Al editarlo, su contenido aparece en el mismo formulario.
- Para citar un mensaje, copia su ID y pégalo en **ID del mensaje citado**. Pulsa una cita para saltar al mensaje original.
- Desde el menú superior del chat puedes exportar e importar la conversación. Se guarda como `.neodoc`, con los mensajes y las citas en `conversacion.json` y los archivos en `multimedia/`, sin incluir el marcado visual de la plantilla. También se admiten exportaciones anteriores.

### Ondas de audio

Las barras del reproductor representan la amplitud del sonido a lo largo del mensaje. Cuando un audio aparece en pantalla, NeoDoc lo carga y dibuja su onda, de modo que al pulsar reproducir suena al momento. Los audios se cargan de uno en uno y los que no llegas a ver no se descargan. Si tu navegador está en modo de ahorro de datos, solo se cargan sus datos básicos. Al guardar, las ondas ya calculadas viajan con el documento y quien lo abra las verá sin esperar. NeoDoc analiza audios de hasta **60 minutos y 48 MiB** cuando el navegador permite leerlos. Estos límites se aplican al dibujo de la onda. Las subidas al servidor tienen un límite distinto.

Si abres el HTML desde el disco, el navegador no deja leer los audios sin tu permiso. Al reproducir uno sin onda aparece **Cargar ondas**: púlsalo y elige la carpeta donde están los audios. Si ya la permitiste al exportar, no hace falta. Se calculan todas las ondas de una vez y nada sale de tu equipo. Guarda después el documento para conservarlas.

## Transcribir con ayuda de una IA

Puedes pedir a un asistente de IA que pase entrevistas, apuntes o conversaciones a un documento de NeoDoc. Entrégale el documento, el material y el archivo [AGENTS.md](./AGENTS.md), que contiene las instrucciones para la IA. Comparte solo la información necesaria y revisa el resultado en una copia antes de sustituir el original.

## Historial y recuperación

| Edición | Dónde se guarda el historial |
| --- | --- |
| HTML | En el navegador. Caduca tras 24 horas de inactividad; guarda el archivo para conservar una copia duradera. |
| PHP y servidor Go | En el servidor, después de iniciar sesión. |
| Programas para Windows y Linux | Dentro del propio programa, mientras editas. Nada queda en el navegador. |

**Borrar historial** elimina los pasos intermedios y las copias recuperables, y conserva el estado inicial y el actual cuando son distintos.

### En los programas para Windows y Linux

El historial incluye también los cambios que aún no has guardado. Si cierras sin guardar o se va la luz, al abrirlo verás un aviso: pulsa **Editar** y abre **Historial** para recuperarlos.

Quien reciba el archivo verá el historial. Para enviar solo la versión actual, expórtala e impórtala en una copia nueva del programa.

### En las demás ediciones

Si dos pestañas modifican el mismo documento y aparece un aviso de conflicto, **exporta el borrador antes de recargar**. Después puedes recuperar los bloques que necesites a partir de esa copia.

Si la última sesión con cambios dejó una copia recuperable, al abrir el documento aparece en la esquina inferior derecha. Pulsa el botón con su fecha y hora para recuperarla; después podrás volver al estado anterior desde el mismo aviso. Mientras editas, las copias se guardan sin avisar; solo verás un aviso si otra pestaña cambió el documento o si no se pudo guardar el historial. Este aviso y los de conflicto se cierran solos a los 30 segundos, o antes con **×**, sin borrar las copias. Si aún necesitas el borrador, expórtalo antes de borrar el historial.

### Notificaciones

Los avisos aparecen en la esquina inferior derecha y se cierran solos: los mensajes breves a los 8 segundos, y los que tienen un botón, los de conflicto y los de copias recuperables a los 30. Si pones el ratón sobre uno, se detiene la cuenta de todos; al salir, empieza de nuevo.

En modo edición, la campana que hay junto a **Historial** abre la lista de avisos de la sesión, con su hora y sus botones. Conserva los 200 más recientes. La lista solo existe mientras la página está abierta: al cerrarla o recargarla se pierde, y no se guarda en el navegador ni en el documento.

## Usar el programa para Windows

1. Copia [NeoDoc.exe](./go/NeoDoc.exe) y ponle el nombre de tu documento, por ejemplo `Apuntes.exe`.
2. Ábrelo. El editor aparece en su propia ventana, sin instalar nada ni pedir contraseña.
3. Edita y pulsa **Guardar**. El documento, el historial, los ajustes y los archivos que añadas con **Subir archivo** van dentro del propio `.exe`.
4. Cierra la ventana y comparte el archivo. Quien lo reciba podrá leerlo y editarlo.

Cada archivo es un documento. Deja `NeoDoc.exe` sin usar y cópialo cada vez que quieras empezar otro.

Conviene saber:

- **`NeoDoc.exe` solo funciona en Windows de 64 bits.** Para Linux está [`NeoDoc-linux`](#en-linux). Para móvil o Mac usa la edición HTML.
- **Windows puede mostrar un aviso** la primera vez, porque el programa no está firmado. Se abre con **Más información > Ejecutar de todas formas**.
- **Muchos correos bloquean los `.exe`.** Compártelo con un enlace de Drive, OneDrive o similar.
- **Guárdalo donde se pueda escribir**, como el Escritorio o Documentos. Si está en un disco distinto al de Windows, puede quedar al lado un archivo oculto terminado en `.anterior`; se borra solo la próxima vez que lo abras.
- **Cada guardado vuelve a escribir el archivo entero.** Con vídeos grandes tarda más.
- **Puedes ver lo que hay dentro** abriéndolo con 7-Zip, como un ZIP.

### En Linux

`NeoDoc-linux` hace lo mismo en Linux de 64 bits (x86-64). Cópialo con el nombre de tu documento, dale permiso para ejecutarse y ábrelo desde una terminal:

```bash
cp NeoDoc-linux Apuntes
chmod +x Apuntes
./Apuntes
```

Se abre en una ventana de Chrome, Chromium, Edge o Brave si tienes alguno; si no, en tu navegador predeterminado. El documento va dentro del archivo, así que un `.exe` no se abre en Linux ni al revés: para pasar un documento de uno a otro, usa **Exportar** e **Importar**.

> [!NOTE]
> La versión para Linux todavía no se ha probado en un equipo real.

### Crear el programa desde el código

Todo el código está en [NeoDoc.go](./go/NeoDoc.go), con el documento y el icono dentro. Instala [Go](https://go.dev/dl/) y, en Windows, haz doble clic en `go/compilar.bat`: crea en la misma carpeta `NeoDoc.exe` y `NeoDoc-linux`, los dos en blanco. Si alguno ya existe, pregunta antes de sustituirlo. Necesita internet la primera vez.

Desde Linux, copia `NeoDoc.go` a una carpeta vacía y ejecuta allí:

```bash
go mod init neodoc
go get golang.org/x/net/html@v0.65.0
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o NeoDoc-linux .
```

## Ejecutar la edición PHP

Usa PHP 8.1 o posterior con la extensión DOM, cookies habilitadas y permisos de escritura para el archivo PHP, su carpeta y el directorio temporal. Las versiones de NeoDoc anteriores a la 2026.12.22 rechazan todos los guardados en PHP 8.3 o inferior. Si te ocurre, actualiza el archivo. NeoDoc guarda el documento en el propio PHP y utiliza archivos auxiliares para el historial y el acceso. No requiere una base de datos.

> [!WARNING]
> **Credenciales iniciales de ambas ediciones PHP**  
> Usuario `admin` · Contraseña `admin`  
> **Cambia la contraseña antes de publicar el archivo o compartir el acceso a la red.** Cualquier persona que conozca estos datos podrá editar el documento y subir archivos. NeoDoc muestra un aviso al iniciar sesión con la contraseña predeterminada.

### Primera prueba en local

Desde la carpeta del archivo PHP, ejecuta `php -S 127.0.0.1:8000 -t .`. Abre [NeoDoc.php](http://127.0.0.1:8000/NeoDoc.php) o [NeoDoc-min.php](http://127.0.0.1:8000/NeoDoc-min.php), pulsa **Editar** e introduce las credenciales iniciales. Detén el servidor con `Ctrl+C`.

### Cambiar las credenciales

Configura las variables de entorno `NEODOC_USERNAME` y `NEODOC_PASSWORD_HASH`. La primera contiene el usuario y la segunda, el hash de una contraseña nueva. Estos valores tienen prioridad sobre las constantes `NEODOC_USUARIO` y `NEODOC_CONTRASENA` del archivo PHP. Si cambias solo el usuario, la contraseña seguirá siendo `admin`.

#### Prueba con credenciales propias en PowerShell 7

Coloca una copia de `NeoDoc.php` en una carpeta de prueba y abre una terminal en esa carpeta. Con `php` disponible en la terminal, ejecuta lo siguiente.

```powershell
$env:NEODOC_USERNAME = Read-Host 'Usuario de edición'
$env:NEODOC_PASSWORD_HASH = Read-Host 'Contraseña de edición' -MaskInput |
    php -r 'echo password_hash(rtrim(fgets(STDIN), chr(13).chr(10)), PASSWORD_DEFAULT);'
php -S 127.0.0.1:8000 -t .
```

Abre [NeoDoc.php en local](http://127.0.0.1:8000/NeoDoc.php) o [NeoDoc-min.php](http://127.0.0.1:8000/NeoDoc-min.php) según el archivo elegido. Pulsa **Editar**, inicia sesión, modifica un bloque y guarda. Recarga para comprobar que se mantiene el cambio. Para detener el servidor, pulsa `Ctrl+C`.

### Publicación en servidor

- El ejemplo de PowerShell solo configura la sesión actual. Define ambas variables de forma permanente en el entorno del servidor PHP y comprueba que las credenciales iniciales ya no funcionan. Evita guardar contraseñas en el repositorio.
- Utiliza HTTPS. Las credenciales de NeoDoc protegen la edición. Si el documento también debe ser privado para los lectores, restringe el acceso desde el servidor web.
- Puedes activar el guardado automático en **Configuración**. Antes de actualizar el PHP con una versión nueva, exporta el documento y conserva una copia del archivo y sus recursos.
- En imágenes y multimedia, **Subir archivo** guarda el recurso en `./multimedia/` y completa la ruta relativa. **Indicar ruta** permite usar un archivo que ya esté disponible.
- Los archivos que subiste y ya no usas se borran solos de `multimedia/` a los 30 días. NeoDoc lo revisa después de guardar y conserva los que aparezcan en el documento, en el historial, en las plantillas o en las copias recuperables del navegador con el que guardas. En PHP mira también los demás documentos de la misma carpeta, pero no los de otras carpetas. Los archivos que copies tú a mano no se tocan, salvo que tengan un nombre como los que pone NeoDoc.
- En los programas para Windows y Linux, los archivos sin uso se descartan al abrir el documento, sin esperar 30 días, y dejan de ocupar espacio cuando se guarda algún cambio.

| Límite de NeoDoc | PHP y servidor Go | Programas para Windows y Linux |
| --- | ---: | ---: |
| Documento guardado | 64 MiB | 64 MiB |
| Historial | 8 MiB | 8 MiB |
| Archivo multimedia que subes | 20 MiB | 500 MiB |
| Archivo descargado de otra web al exportar | 20 MiB | 200 MiB |
| Importación de un documento, sin contar sus archivos | 128 MiB | 128 MiB |

El alojamiento puede imponer límites inferiores. Para aceptar archivos de 20 MiB, revisa `upload_max_filesize` y deja margen en `post_max_size` para los datos del formulario. Para que el servidor pueda descargar al exportar las imágenes de otras webs, PHP necesita `allow_url_fopen` activado y la extensión OpenSSL.

## Ejecutar el servidor Go

Hace lo mismo que la edición PHP con un solo programa. Tiene dos partes: `go-server/servidor/`, con el programa, el usuario y la contraseña, y `go-server/pagina/`, con el documento y sus archivos. Con Docker instalado, desde la carpeta `go-server/servidor`:

```bash
docker compose up -d --build
docker exec -it neodoc /app clave USUARIO
```

El segundo comando crea tu usuario y te pide la contraseña. Hasta entonces se entra con `admin` / `admin`: cámbialo antes de publicarlo. Los permisos, el uso con un proxy inverso y las actualizaciones están en su [guía](./go-server/README.md).

## Cómo está organizado el proyecto

```
NeoDoc/
├── html/
│   ├── NeoDoc.html        # Edición HTML
│   └── NeoDoc-min.html    # La misma, más ligera
├── php/
│   ├── NeoDoc.php         # Edición PHP
│   └── NeoDoc-min.php     # La misma, más ligera
├── go/
│   ├── NeoDoc.exe         # Programa para Windows
│   ├── NeoDoc-linux       # Programa para Linux
│   ├── NeoDoc.go          # Todo el código de los dos programas
│   └── compilar.bat       # Crea los dos a partir de NeoDoc.go
├── go-server/
│   ├── servidor/          # El programa del servidor y su configuración
│   └── pagina/            # El documento y sus archivos
├── README.md              # Esta guía
├── AGENTS.md              # Instrucciones para asistentes de IA
├── LICENCIA.txt           # Licencia de NeoDoc y de sus componentes
└── Pendientes NeoDoc.md   # Mejoras propuestas y sin hacer
```

### Qué comparten las ediciones

Todas llevan dentro el mismo **editor** y empiezan con el mismo **documento de ejemplo**. Cambia lo que los rodea: quién abre el documento y dónde se guarda.

| Edición | Quién muestra el documento | Dónde se guarda | Qué necesita |
| --- | --- | --- | --- |
| HTML | El navegador | En el archivo que elijas al guardar | Un navegador |
| PHP | El servidor web | En el propio `NeoDoc.php` | PHP 8.1 o posterior |
| Servidor Go | Su propio servidor | En `go-server/pagina/` | Docker o Go |
| Programa para Windows | El propio programa, en una ventana de Edge o en tu navegador | Dentro del `.exe` | Windows de 64 bits |
| Programa para Linux | El propio programa, en una ventana de tu navegador | Dentro del propio archivo | Linux de 64 bits y un navegador |

Las ediciones no se conectan entre sí: cada una guarda su propio documento. Para pasar uno de una edición a otra, usa **Exportar** e **Importar**.

### De dónde sale cada archivo

```
Editor + documento de ejemplo
├── NeoDoc.html ── minificar ──> NeoDoc-min.html
└── NeoDoc.php ─── minificar ──> NeoDoc-min.php
    ├── su documento ──> go-server/pagina/documento.html
    └── su documento ──> NeoDoc.go ── compilar.bat ─┬─> NeoDoc.exe
                                                   └─> NeoDoc-linux
```

Si cambias el código, sigue ese orden: un cambio en `NeoDoc.php` no llega al servidor Go ni a los programas hasta que actualizas su documento.

## Licencia

Consulta los términos de uso y distribución en [LICENCIA.txt](./LICENCIA.txt). Ese archivo reúne también las licencias de los componentes integrados: Electrolize, DOMPurify, Highlight.js, Babel/regenerator-runtime y las librerías de Go. Si compartes NeoDoc, adjúntalo.
