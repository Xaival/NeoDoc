# NeoDoc

**NeoDoc** es un editor de documentos interactivos que funciona en el navegador. Permite combinar texto, fórmulas, tablas, imágenes, audio, vídeo, código y contenido personalizado en una página adaptable. Incluye un documento de ejemplo para explorar las distintas secciones.

## Versiones

| Archivo | Funcionamiento | Guardado |
| --- | --- | --- |
| `NeoDoc.html` | Se abre directamente en un navegador; no necesita servidor. | Guarda una copia HTML que puedes volver a abrir o compartir. |
| `NeoDoc.php` | Se ejecuta en un servidor con PHP. La consulta es pública para quien tenga acceso a la página y la edición requiere credenciales. | Actualiza el archivo PHP del servidor mediante guardado manual o automático. |
| `NeoDoc-min.html` y `NeoDoc-min.php` | Versiones minificadas de las dos ediciones anteriores. | Usan el mismo sistema de guardado de su edición correspondiente. |

Los archivos principales del repositorio están en [`Proyecto`](./Proyecto). Puedes [abrir la versión HTML publicada](https://xaival.github.io/NeoDoc/Proyecto/NeoDoc.html) para probarla. Para conservar cambios en un archivo propio, descarga la edición HTML y guarda tu documento.

## Primeros pasos con HTML

1. Descarga `NeoDoc.html` o `NeoDoc.min.html` y ábrelo en el navegador.
2. En el menú lateral, pulsa **Editar**. Añade o modifica secciones y usa **Vista** para comprobar el resultado.
3. Pulsa **Guardar** y elige dónde guardar el archivo. Si el navegador no ofrece un selector de destino, se descargará una copia HTML.
4. Abre esa copia para continuar con el documento guardado.

El archivo incluye el editor y el contenido del documento. Puede usarse sin conexión cuando los recursos necesarios estén incrustados o disponibles localmente. Las URL externas necesitan acceso a sus servidores; si utilizas rutas relativas, conserva la relación entre el documento y sus archivos al moverlos.

El historial de la edición HTML se guarda en el almacenamiento local del navegador, no en el archivo HTML. Si dos pestañas detectan un conflicto, NeoDoc puede conservar un borrador de la pestaña y ofrecer su exportación a JSON. Usa **Guardar** para actualizar el archivo que quieres conservar o compartir.

## Primeros pasos con PHP

### Requisitos

- PHP 8.1 o posterior con la extensión **DOM** habilitada.
- Permisos para que PHP pueda escribir en la carpeta de trabajo, actualizar el propio archivo y utilizar el directorio temporal.
- Cookies habilitadas en el navegador para mantener la sesión de edición.

No se necesita una base de datos. El documento se guarda en el propio PHP; el historial y el control de acceso utilizan archivos auxiliares.

### Configuración y prueba local

1. Coloca `NeoDoc.php` o `NeoDoc.min.php` en una carpeta de trabajo.
2. Configura `NEODOC_USUARIO` y una contraseña distinta de la predeterminada. También puedes definir `NEODOC_PASSWORD_HASH` en el entorno del servidor con un hash generado mediante `password_hash`.
3. Desde esa carpeta, inicia el servidor de desarrollo de PHP:

   ```sh
   php -S 127.0.0.1:8000 -t .
   ```

4. Abre `http://127.0.0.1:8000/NeoDoc.php` —o la ruta del archivo minificado—, pulsa **Editar** e introduce las credenciales.
5. Haz un cambio, pulsa **Guardar** y recarga para comprobarlo.

En un servidor público, utiliza HTTPS. La contraseña controla la edición; si necesitas restringir también la consulta, configura esa restricción en el servidor web.

### Guardado e historial

- **Guardar** actualiza el archivo del servidor. En configuración puedes activar el guardado automático.
- El historial puede activarse o desactivarse. En PHP, las revisiones se conservan en un archivo auxiliar del servidor cuando hay una sesión autorizada.
- Si el archivo cambió desde que abriste la página, NeoDoc rechaza el guardado para evitar sobrescribir la versión más reciente. Exporta tu trabajo a JSON antes de recargar.
- Los límites del propio PHP son 64 MiB por documento guardado y 8 MiB para el historial; el alojamiento puede imponer límites inferiores.

## Crear y organizar el documento

En modo **Editar**, utiliza los controles de cada sección para añadir, configurar, duplicar, mover o eliminar contenido. Puedes seleccionar varias secciones con el lazo y copiarlas, cortarlas o pegarlas. Al escribir `/` al principio de una sección de texto vacía se abre el selector de tipos; continúa escribiendo para filtrar y usa las flechas y **Enter** para elegir.

Las secciones pueden colocarse en distribuciones de una, dos o tres columnas. Las agrupaciones, pestañas y desplegables permiten organizar contenido anidado. Un título también puede configurarse como desplegable para contener secciones.

El menú lateral genera un índice a partir de los títulos. En **Configuración** puedes activar la numeración, plegar los niveles secundarios y limitar los títulos a una línea con puntos suspensivos.

### Tipos de sección

| Sección | Descripción |
| --- | --- |
| **Título** | Encabezado de nivel configurable; puede funcionar como desplegable. |
| **Texto** | Texto con formato, enlaces, listas, alineación y fórmulas insertadas. |
| **Desplegable** | Contenedor que se abre o se cierra y puede contener otras secciones. |
| **Agrupación** | Reúne varias secciones en un mismo bloque. |
| **Pestañas** | Organiza contenido en paneles con pestañas. |
| **Tabla** | Celdas editables con opciones de filas, columnas, dimensiones, cabeceras, bordes y colores. |
| **Ecuación** | Fórmula independiente con estructuras, operadores y símbolos. |
| **Iframe** | Página o recurso web incrustado con opciones de tamaño. |
| **Imagen** | Imagen desde URL, ruta relativa o datos incrustados; dispone de visor con zoom y navegación. |
| **Multimedia** | Audio o vídeo desde URL, ruta relativa o datos incrustados. |
| **Código** | Código con selección de lenguaje, resaltado de sintaxis, leyenda y botón de copia. |
| **Personalizado** | Contenido HTML y CSS propio que puede guardarse como plantilla reutilizable. |

### Fórmulas

Puedes crear una sección de ecuación o insertar una fórmula dentro de un texto con el botón **fx** de la barra de formato. Al editar una fórmula aparece una barra con estructuras y símbolos para introducir fracciones, raíces, índices y otros elementos. Los signos insertados desde la barra se tratan como elementos independientes.

### Apariencia y código personalizado

En **Configuración** puedes cambiar la fuente, los colores y las transparencias de los temas claro y oscuro, además del icono de la pestaña. La pestaña **Código** permite editar CSS y JavaScript personalizados del documento.

El CSS se aplica desde la configuración. Los cambios en el JavaScript personalizado se guardan en el documento y entran en funcionamiento cuando guardas y vuelves a abrir o recargar la versión guardada. El código personalizado se ejecuta en la página, por lo que conviene utilizar solo código de confianza.

Las plantillas de ejemplo incluyen chats personalizados de WhatsApp, Instagram y Twitter. En edición permiten modificar el perfil y gestionar mensajes; WhatsApp e Instagram incluyen ejemplos de audio. Los chats se adaptan al tema claro u oscuro de la página.

## Importar y exportar JSON

En modo **Editar**, **Exportar** crea un JSON con el título, el contenido, el icono, las plantillas y la configuración del documento, incluidos apariencia, CSS y JavaScript personalizados. **Importar** carga esos datos y reemplaza el contenido abierto: exporta primero una copia si necesitas conservarlo.

El JSON permite trasladar documentos entre HTML y PHP, y entre versiones normales y minificadas. La aplicación de destino conserva su propio código; no se sustituye por el de la versión desde la que se exportó. En las versiones minificadas, la importación también compacta comentarios y espacios estructurales del HTML que no forman parte del contenido. El historial de revisiones no se transfiere con el documento.

Si importas JavaScript personalizado, guarda el documento y vuelve a abrirlo o recárgalo para activarlo.

## Licencia y componentes

NeoDoc se distribuye bajo la **Licencia NeoDoc**. Consulta [LICENCIA.txt](./LICENCIA.txt) para los términos del proyecto. Los archivos incluyen también los avisos de licencia de los componentes de terceros integrados, entre ellos Electrolize, DOMPurify, Highlight.js y Babel/regenerator-runtime.
