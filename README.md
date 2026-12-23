# NeoDoc

**Editor de documentos interactivos por bloques · Beta 2026.12.23**

Crea una guía, unos apuntes o un manual con índice navegable, tablas, fórmulas, imágenes y contenido desplegable. Con la edición HTML, el documento y el editor viajan juntos en un archivo. Con la edición PHP, puedes publicar el documento en tu servidor y editarlo desde el navegador.

[Probar NeoDoc en el navegador](https://xaival.github.io/NeoDoc/Proyecto/NeoDoc.html) · [Descargar el proyecto en ZIP](https://github.com/Xaival/NeoDoc/archive/refs/heads/main.zip) · [Ver el repositorio](https://github.com/Xaival/NeoDoc)

[Primeros pasos](#empieza-con-html) · [Mover secciones](#copiar-y-mover-secciones-entre-documentos) · [Conversaciones](#plantillas-de-chat) · [Transcripción con IA](#transcribir-con-ayuda-de-una-ia) · [Instalación PHP](#ejecutar-la-edición-php)

## Elige una edición

| Si quieres… | Archivo normal | Archivo minificado |
| --- | --- | --- |
| Trabajar en tu equipo y compartir un archivo que se abre en el navegador | [NeoDoc.html](./NeoDoc.html) | [NeoDoc-min.html](./NeoDoc-min.html) |
| Editar con credenciales y guardar los cambios en un servidor | [NeoDoc.php](./NeoDoc.php) | [NeoDoc-min.php](./NeoDoc-min.php) |

Las variantes minificadas ocupan menos espacio y ofrecen las mismas funciones que su edición normal. Si vas a modificar el código fuente, te resultará más fácil trabajar con los archivos normales.

## Empieza con HTML

1. Descarga el ZIP, extráelo y abre `Proyecto/NeoDoc.html` en tu navegador. También puedes empezar con la [demo](https://xaival.github.io/NeoDoc/Proyecto/NeoDoc.html).
2. Pulsa **Editar** en el menú lateral. El documento de ejemplo muestra cada tipo de bloque y sus variantes: listas con secciones, títulos con color propio en el índice, tablas con distintos diseños o conversaciones con citas.
3. En un bloque de texto vacío, escribe `/` para abrir el menú de creación. Filtra escribiendo el nombre o prueba `/h2` para crear un subtítulo.
4. Pulsa **Vista** para comprobar cómo se verá el documento y **Guardar** para elegir el archivo de destino. Si el navegador no ofrece un selector, descargará una copia.
5. Para continuar otro día, abre el HTML que guardaste.

**Para compartir un solo archivo sin conexión**, incrusta las imágenes y los medios en Base64. Si usas rutas relativas, envía también los archivos y conserva la estructura de carpetas. Los recursos enlazados a sitios externos necesitan acceso a esos sitios.

### Imágenes, audio y vídeo

Si el documento está en `Curso/Guía.html` y la foto está en `Curso/multimedia/portada.jpg`, escribe `./multimedia/portada.jpg` en **Indicar ruta**. Puedes mover la carpeta `Curso` completa y conservar el enlace.

Si una imagen, un audio o un vídeo local no se puede cargar, aparece un aviso abajo a la derecha con la ruta afectada. Los fallos simultáneos se agrupan. Comprueba el nombre del archivo, las mayúsculas y los permisos. Los recursos de carga diferida pueden mostrar el aviso al acercarte a ellos.

En documentos grandes, NeoDoc aplaza la carga de medios y el cálculo de las ondas de audio hasta que te acercas al contenido. Para reducir el tamaño del documento, puedes dejar los archivos más pesados en una carpeta junto a él.

## Organiza el contenido

| Bloques | Qué puedes hacer |
| --- | --- |
| Título y texto | Crear encabezados, listas, enlaces y fórmulas en línea. El índice lateral se genera a partir de los títulos y destaca el apartado actual. |
| Desplegable, agrupación y pestañas | Anidar secciones, plegar detalles, usar el desplegable como viñeta o elemento numerado, enlazar una agrupación y distribuir el contenido en una, dos o tres columnas. |
| Tabla | Pegar rangos de celdas, ajustar filas y columnas y elegir bordes y colores independientes para los temas claro y oscuro. |
| Ecuación | Componer fracciones, raíces, índices y otras expresiones. El botón **fx** permite insertar una fórmula dentro de un párrafo. |
| Imagen y multimedia | Mostrar imágenes con zoom, reproducir audio o vídeo y añadir enlaces a imágenes. |
| Iframe | Incrustar una página que lo permita y ajustar sus permisos y su carga. |
| Código | Elegir el lenguaje, resaltar la sintaxis y copiar el fragmento. |
| Personalizado | Crear bloques con HTML y CSS, guardarlos como plantillas y reutilizar las plantillas de conversación. |

Desde **Configuración** puedes cambiar el icono del documento, el comportamiento del índice, la sangría de los títulos, la tipografía, el espacio entre párrafos y los colores de ambos temas. En **Ayuda** encontrarás la versión instalada y el enlace al proyecto.

**Índice en una línea** viene activado y acorta los títulos largos con puntos suspensivos. Puedes desactivarlo en **Configuración > General**. La elección se guarda con el documento.

> [!NOTE]
> El **espaciado entre párrafos** y la **sangría de títulos** se guardan en el navegador, no en el documento. Otra persona, u otro navegador, verá los valores de serie: 10 px y sangría activada.

### Listas con secciones

Un desplegable puede mostrarse como lista. Pulsa **Editar** en el bloque y elige **Viñeta** o **Numerada** en **Mostrar como**. En lectura se ve igual que una lista de un bloque de texto, pero cada elemento puede contener imágenes, tablas u otras listas.

- En **Numerada**, deja el número vacío para continuar la serie o escribe uno para empezar desde ahí. El siguiente elemento continúa a partir de él.
- Para anidar, coloca un elemento dentro de otro.

### Color de texto y resaltado

Selecciona un fragmento y mueve el selector de **color de texto** o **resaltado** para ver el resultado. NeoDoc aplica el formato al confirmar el color. Puedes probar varios tonos sin crear una revisión por cada movimiento.

### Atajos y gestos

| Acción | Resultado |
| --- | --- |
| Escribir `/`, usar las flechas y pulsar Intro | Elegir un tipo de bloque sin salir del teclado. |
| Arrastrar el tirador de un bloque | Mover el bloque hasta la posición marcada en azul. Gira la rueda o acércate al borde superior o inferior para recorrer el documento sin soltarlo. `Esc` cancela. |
| Arrastrar desde un espacio libre | Seleccionar varios bloques con el lazo. |
| Elegir **Copiar formato**, seleccionar otro bloque del mismo tipo y pulsar `Ctrl+V` | Aplicar los ajustes de formato al destino. |
| Pulsar Intro dos veces rápidamente en un título o texto | Crear un bloque de texto debajo. |
| Pulsar Intro dos veces rápidamente en la última fila de una tabla | Añadir una fila y continuar en la misma columna. |
| Pulsar ↑ o ↓ en la primera o última línea de un bloque de texto | Pasar al bloque anterior o siguiente. |
| Usar las flechas dentro de una tabla | Pasar a la celda contigua al alcanzar el extremo del texto. |
| Pegar varias celdas en una tabla | Distribuir los valores y dejar seleccionado el rango pegado. Puedes copiarlo otra vez o pulsar `Esc` para quitar la selección. |
| Seleccionar celdas y pulsar `Supr` | Vaciar su contenido. Si seleccionas una fila o columna completa desde su control, `Supr` elimina esa fila o columna. |
| Hacer clic derecho sobre un rango | Añadir o eliminar varias filas o columnas según la selección. |
| Pulsar `Ctrl+Z` o `Ctrl+Y` | Deshacer o rehacer con el historial activo. |

## Copiar y mover secciones entre documentos

Abre los dos documentos en **Editar**. Para arrastrar con el ratón, coloca las ventanas una al lado de la otra. Puedes seleccionar varios bloques antes de empezar.

| Acción | Cómo hacerlo |
| --- | --- |
| Copiar con el ratón | Mantén pulsada **Alt** al empezar a arrastrar el tirador, llévalo al otro documento y suéltalo en la línea azul. |
| Mover con el ratón | Empieza a arrastrar con **Alt** y mantén pulsada **Mayús** al soltar en el otro documento. El origen retira la selección cuando recibe la confirmación del destino. |
| Copiar con el teclado | Selecciona los bloques por el tirador y pulsa `Ctrl+C`. Selecciona un bloque en el destino y pulsa `Ctrl+V` para insertarlos debajo. |
| Cortar con el teclado | Usa `Ctrl+X` y después `Ctrl+V`. Si falla el pegado, vuelve al origen y pulsa `Ctrl+Z` con el historial activo. |

Para confirmar un traslado con **Mayús**, ambas páginas deben compartir origen web (protocolo, servidor y puerto). Si el navegador impide la comunicación, comprueba si el original sigue en su sitio. Al trabajar con archivos locales, lo más seguro es copiar, comprobar el destino y después eliminar el original.

Guarda el destino y, si has movido contenido, también el origen. Los medios incrustados viajan con los bloques. Las rutas relativas se resuelven desde la nueva ubicación. Copia también los archivos externos necesarios.

## Guardar, importar y combinar documentos

**Guardar** conserva el documento en su edición actual. **Exportar** crea un JSON que puedes abrir en otra edición de NeoDoc, incluidas las variantes minificadas.

| Para… | Usa… | Qué se conserva |
| --- | --- | --- |
| Trasladar un documento completo | **Exportar** en el origen y **Importar** en el destino | Se cargan el título, el icono, los bloques, las plantillas y la configuración del origen. Se reemplaza el documento abierto. |
| Añadir los bloques de otro documento sin borrar el actual | Arrastra un JSON de documento sobre el editor en modo **Editar** | Se insertan los bloques del JSON en la línea azul. El documento abierto mantiene su título, icono, configuración y plantillas. |
| Trasladar una conversación | Menú de la esquina superior del chat | Se intercambian los datos de esa conversación, por separado del resto del documento. |

Para combinar dos documentos, exporta el primero, abre el segundo y arrastra el JSON sobre el bloque junto al que quieras insertarlo. La mitad superior del bloque coloca el contenido antes y la inferior lo coloca después. Puedes deshacer la inserción con `Ctrl+Z`.

El JSON del documento no incluye el historial de revisiones. Los archivos referenciados mediante rutas o URL siguen siendo externos. Si cambias de servidor, copia también los recursos necesarios.

> [!IMPORTANT]
> Una importación completa puede incluir CSS y JavaScript personalizados. Revisa el origen del archivo antes de importarlo. El JavaScript personalizado se activa al guardar y volver a abrir el documento.

### Pasar un documento a una versión nueva

Cada archivo guardado lleva dentro la versión del editor con la que se creó. Descargar un NeoDoc nuevo no actualiza los documentos que ya tenías. Consulta la versión en **Configuración > Ayuda**.

1. Abre el documento antiguo y pulsa **Exportar**.
2. Abre el NeoDoc nuevo y pulsa **Importar**.
3. Revisa el resultado y guárdalo con otro nombre. Conserva el original hasta comprobarlo.

Las exportaciones hechas con versiones anteriores a la 2026.12.22 no incluyen **Numerar el índice** ni **Índice en una línea**. Revisa esos dos ajustes después de importar. El historial no se traslada. El reproductor de audio de los chats se actualiza solo, salvo que hayas modificado su código.

### Plantillas de chat

En **Personalizado** puedes crear conversaciones con la apariencia de WhatsApp, Instagram, Twitter o Google Hangouts. Son ejemplos editables dentro del documento. No se conectan a cuentas reales.

- Las cuatro plantillas tienen el mismo ancho y el mismo alto. En pantallas bajas se reducen por igual y los mensajes se recorren dentro del chat.
- Configura el contacto y añade texto, imágenes, audio o vídeo. Puedes subir varias imágenes de una vez.
- Abre el menú de un mensaje para editarlo, citarlo o copiar su ID. Pulsa una cita para saltar al mensaje original.
- Desde el menú superior del chat puedes exportar e importar la conversación. El JSON guarda los datos de los mensajes, los archivos y las citas sin incluir el marcado visual de la plantilla. También se admiten exportaciones anteriores.

### Ondas de audio

Las barras del reproductor representan la amplitud del sonido a lo largo del mensaje. Cuando un audio aparece en pantalla, NeoDoc lo carga y dibuja su onda, de modo que al pulsar reproducir suena al momento. Los audios se cargan de uno en uno y los que no llegas a ver no se descargan. Si tu navegador está en modo de ahorro de datos, solo se cargan sus datos básicos. Al guardar, las ondas ya calculadas viajan con el documento y quien lo abra las verá sin esperar. NeoDoc analiza audios de hasta **60 minutos y 48 MiB** cuando el navegador permite leerlos. Estos límites se aplican al dibujo de la onda. Las subidas al servidor PHP tienen un límite distinto.

Si abres el HTML desde el disco y aparece **Mostrar onda**, pulsa el botón y selecciona el mismo archivo de audio. El navegador podrá leerlo para calcular la onda sin modificar la ruta guardada.

## Transcribir con ayuda de una IA

Junto a los archivos de NeoDoc encontrarás [AGENTS.md](./AGENTS.md), una guía para asistentes que trabajan con el proyecto. Si tu herramienta no la lee automáticamente, adjúntala junto con el documento de destino y la fuente que quieras transcribir. Comparte únicamente la información necesaria.

Ejemplo de petición para añadir una entrevista a un documento existente.

> Lee AGENTS.md. Transcribe el audio al final de la sección «Entrevistas» de mi documento. Respeta los turnos de palabra y marca como [inaudible] los fragmentos que no se entiendan. Conserva los demás bloques, enlaces y archivos. Entrégame una copia editable y dime qué has podido comprobar.

Para trabajar con una conversación, exporta el JSON desde el menú del chat. El formato `NeoDoc-chat` versión 2 conserva los mensajes, remitentes, fechas, adjuntos y citas. El formato `NeoDoc` versión 1 corresponde al documento completo. Importa cada uno desde su menú y revisa el resultado en una copia antes de sustituir el original.

## Historial y recuperación

En **HTML**, el historial se guarda en el navegador y caduca tras 24 horas de inactividad. NeoDoc comprueba la caducidad al ejecutarse. Guarda el archivo para conservar una copia duradera.

En **PHP**, una sesión autorizada puede guardar las revisiones en el servidor. **Borrar historial** elimina los pasos intermedios y las copias recuperables, y conserva el estado inicial y el actual cuando son distintos.

Si dos pestañas modifican el mismo documento y aparece un aviso de conflicto, **exporta el borrador antes de recargar**. Después puedes recuperar los bloques que necesites a partir de esa copia.

Los avisos de recuperación aparecen en la esquina inferior derecha. Pulsa **×** para ocultarlos sin borrar las copias. Para recuperar una versión, usa el botón que muestra su fecha y hora. Si aún necesitas el borrador, expórtalo antes de borrar el historial.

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

| Límite de NeoDoc | Tamaño máximo |
| --- | ---: |
| Documento guardado en PHP | 64 MiB |
| Historial en PHP | 8 MiB |
| Archivo multimedia subido al servidor | 20 MiB |
| Importación de un documento JSON | 128 MiB |

El alojamiento puede imponer límites inferiores. Para aceptar archivos de 20 MiB, revisa `upload_max_filesize` y deja margen en `post_max_size` para los datos del formulario.

## Licencia

Consulta los términos de uso y distribución en [LICENCIA.txt](https://github.com/Xaival/NeoDoc/blob/main/LICENCIA.txt). Los archivos de NeoDoc incluyen los avisos de los componentes integrados, entre ellos Electrolize, DOMPurify, Highlight.js y Babel/regenerator-runtime.
