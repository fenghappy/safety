var TEMPLATE_TAGS = [{
        id: 1,
        name: 'RId',
        description: '收件人的唯一 ID。'
    },
    {
        id: 2,
        name: 'FirstName',
        description: '收件人的名。'
    },
    {
        id: 3,
        name: 'LastName',
        description: '收件人的姓。'
    },
    {
        id: 4,
        name: 'Position',
        description: '收件人的职位。'
    },
    {
        id: 5,
        name: 'From',
        description: '邮件发件地址。'
    },
    {
        id: 6,
        name: 'TrackingURL',
        description: '用于跟踪邮件打开情况的 URL。'
    },
    {
        id: 7,
        name: 'Tracker',
        description: '插入隐藏跟踪图片的 HTML 标签（推荐优先使用它，而不是 TrackingURL）。'
    },
    {
        id: 8,
        name: 'URL',
        description: '你的 Gophish 监听地址。'
    },
    {
        id: 9,
        name: 'BaseURL',
        description: '移除路径与 rid 参数后的基础 URL，适合拼接静态资源链接。'
    },
    {
        id: 10,
        name: 'QRCodeURL',
        description: '当前钓鱼链接对应的二维码图片地址，可用于自定义 <img> 标签。'
    },
    {
        id: 11,
        name: 'QRImageTag',
        description: '包含当前钓鱼链接二维码的 HTML <img> 标签，可直接插入邮件 HTML。'
    }
];

var textTestCallback = function (range) {
    if (!range.collapsed) {
        return null;
    }

    return CKEDITOR.plugins.textMatch.match(range, matchCallback);
}

var matchCallback = function (text, offset) {
    var pattern = /\{{2}\.?([A-z]|\})*$/,
        match = text.slice(0, offset)
        .match(pattern);

    if (!match) {
        return null;
    }

    return {
        start: match.index,
        end: offset
    };
}

/**
 * 
 * @param {regex} matchInfo - The matched text object
 * @param {function} callback - The callback to execute with the matched data
 */
var dataCallback = function (matchInfo, callback) {
    var data = TEMPLATE_TAGS.filter(function (item) {
        var itemName = '{{.' + item.name.toLowerCase() + '}}';
        return itemName.indexOf(matchInfo.query.toLowerCase()) == 0;
    });

    callback(data);
}

/**
 * 
 * @param {CKEditor} editor - The CKEditor instance.
 * 
 * Installs the autocomplete plugin to the CKEditor.
 */
var setupAutocomplete = function (editor) {
    editor.on('instanceReady', function (evt) {
        var itemTemplate = '<li data-id="{id}">' +
            '<div><strong class="item-title">{name}</strong></div>' +
            '<div><i>{description}</i></div>' +
            '</li>',
            outputTemplate = '[[.{name}]]';

        var autocomplete = new CKEDITOR.plugins.autocomplete(evt.editor, {
            textTestCallback: textTestCallback,
            dataCallback: dataCallback,
            itemTemplate: itemTemplate,
            outputTemplate: outputTemplate
        });

        // We have to use brackets for the output template tag and 
        // then manually replace them due to the way CKEditor's 
        // templating works.
        autocomplete.getHtmlToInsert = function (item) {
            var parsedTemplate = this.outputTemplate.output(item);
            parsedTemplate = parsedTemplate.replace("[[", "{{").replace("]]", "}}")
            return parsedTemplate
        }
    });
}
