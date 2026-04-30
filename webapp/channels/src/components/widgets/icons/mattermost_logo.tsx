// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.
//
// binarybeachio: replaced upstream Mattermost SVG with bb-logo. This component
// is reused 18+ places (about modal, system notice, post avatars when no profile
// pic, license panel, linking landing page, etc.) — patching once rebrands all
// of them. Component name + i18n key kept (`MattermostLogo`,
// `generic_icons.mattermost`) so upstream's renders/tests still match.

import React from 'react';
import {useIntl} from 'react-intl';

import logo from 'images/bb-logo.png';

export default function MattermostLogo(props: React.HTMLAttributes<HTMLSpanElement>) {
    const {formatMessage} = useIntl();
    return (
        <span {...props}>
            <img
                src={logo}
                alt={formatMessage({id: 'generic_icons.mattermost', defaultMessage: 'BinaryBeach.io Chat Logo'})}
                style={{
                    width: '100%',
                    height: '100%',
                    objectFit: 'contain',
                    borderRadius: '8%',
                }}
            />
        </span>
    );
}
